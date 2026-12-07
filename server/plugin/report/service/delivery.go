package service

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jordan-wright/email"
	systemConfig "github.com/kumo-group/koauth/core/config"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"gorm.io/gorm"
)

const (
	deliveryStatusQueued  = "queued"
	deliveryStatusRunning = "running"
	deliveryStatusSuccess = "success"
	deliveryStatusFailed  = "failed"
	deliveryLeaseDuration = 2 * time.Minute
	maxDeliveryAttempts   = 5
	deliveryTimeout       = 30 * time.Second
)

var deliveryWorkerOnce sync.Once

func createDeliveryOutbox(tx *gorm.DB, run model.Run) error {
	if run.ScheduleID == nil {
		return nil
	}
	var schedule model.Schedule
	if err := tx.First(&schedule, *run.ScheduleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	var recipients []string
	if err := json.Unmarshal(schedule.RecipientsJSON, &recipients); err != nil {
		return fmt.Errorf("调度收件人配置损坏: %w", err)
	}
	for _, recipient := range recipients {
		entry := model.DeliveryLog{RunID: run.ID, ScheduleID: run.ScheduleID, Recipient: recipient, Status: deliveryStatusQueued}
		if err := tx.Create(&entry).Error; err != nil {
			return err
		}
	}
	return nil
}

func StartDeliveryWorker(ctx context.Context) {
	deliveryWorkerOnce.Do(func() {
		workerID := "delivery:" + uuid.NewString()
		go deliveryWorkerLoop(ctx, workerID)
		wakeDeliveryWorker()
		logger.Bg().Mod("report").Info("报表邮件投递 Worker 已启动")
	})
}

func deliveryWorkerLoop(ctx context.Context, workerID string) {
	runReportWorkerLoop(ctx, deliveryWorkerWake, reportWorkerFallbackInterval, func() {
		claimed, err := pollDeliveryWorkerOnce(ctx, workerID)
		if err != nil {
			logger.Bg().Mod("report").Err(err).Error("领取报表邮件投递任务失败")
		}
		if claimed {
			wakeDeliveryWorker()
		}
	})
}

func pollDeliveryWorker(ctx context.Context, workerID string) error {
	_, err := pollDeliveryWorkerOnce(ctx, workerID)
	return err
}

func pollDeliveryWorkerOnce(ctx context.Context, workerID string) (bool, error) {
	if global.KMA_DB == nil || !plugin.GetConfig().DeliveryWorkerEnabled {
		return false, nil
	}
	entry, claimed, err := claimDelivery(ctx, workerID)
	if err != nil || !claimed {
		return false, err
	}
	executeDelivery(ctx, entry)
	return true, nil
}

func claimDelivery(ctx context.Context, workerID string) (model.DeliveryLog, bool, error) {
	systemCtx := datascope.WithSystem(ctx)
	now := time.Now().UTC()
	db := global.KMA_DB.WithContext(systemCtx)
	if err := db.Model(new(model.DeliveryLog)).
		Where("status = ? AND lease_until < ? AND attempt < ?", deliveryStatusRunning, now, maxDeliveryAttempts).
		Updates(map[string]any{"status": deliveryStatusQueued, "lease_owner": "", "lease_until": nil, "next_retry_at": now}).Error; err != nil {
		return model.DeliveryLog{}, false, err
	}
	if err := db.Model(new(model.DeliveryLog)).
		Where("status = ? AND lease_until < ? AND attempt >= ?", deliveryStatusRunning, now, maxDeliveryAttempts).
		Updates(map[string]any{"status": deliveryStatusFailed, "lease_owner": "", "lease_until": nil, "error": "投递 Worker 多次中断"}).Error; err != nil {
		return model.DeliveryLog{}, false, err
	}
	candidateQuery := func() *gorm.DB {
		return db.Model(new(model.DeliveryLog)).
			Where("status = ? AND (next_retry_at IS NULL OR next_retry_at <= ?)", deliveryStatusQueued, now)
	}
	var ready int64
	if err := candidateQuery().Count(&ready).Error; err != nil {
		return model.DeliveryLog{}, false, err
	}
	if ready == 0 {
		return model.DeliveryLog{}, false, nil
	}

	var candidate model.DeliveryLog
	result := candidateQuery().Order("id ASC").Limit(1).Find(&candidate)
	if result.Error != nil {
		return model.DeliveryLog{}, false, result.Error
	}
	if result.RowsAffected == 0 {
		return model.DeliveryLog{}, false, nil
	}
	leaseUntil := now.Add(deliveryLeaseDuration)
	result = db.Model(new(model.DeliveryLog)).
		Where("id = ? AND status = ?", candidate.ID, deliveryStatusQueued).
		Updates(map[string]any{"status": deliveryStatusRunning, "attempt": gorm.Expr("attempt + 1"), "lease_owner": workerID, "lease_until": leaseUntil})
	if result.Error != nil || result.RowsAffected != 1 {
		return model.DeliveryLog{}, false, result.Error
	}
	if err := db.First(&candidate, candidate.ID).Error; err != nil {
		return model.DeliveryLog{}, false, err
	}
	return candidate, true, nil
}

func executeDelivery(ctx context.Context, entry model.DeliveryLog) {
	systemCtx := datascope.WithSystem(ctx)
	var run model.Run
	if err := global.KMA_DB.WithContext(systemCtx).Preload("Artifact").First(&run, entry.RunID).Error; err != nil || run.Status != model.RunStatusSuccess || run.Artifact == nil {
		finishDelivery(entry, errors.New("报表导出文件不可用"), false)
		return
	}
	var report model.Report
	if err := global.KMA_DB.WithContext(systemCtx).First(&report, run.ReportID).Error; err != nil {
		finishDelivery(entry, errors.New("报表不存在"), false)
		return
	}
	expires := "未设置"
	if run.Artifact.ExpiresAt != nil {
		expires = run.Artifact.ExpiresAt.Format("2006-01-02 15:04:05")
	}
	body := fmt.Sprintf("<p>报表 <strong>%s</strong> 已生成。</p><p>文件：%s</p><p>请登录系统，在自定义报表的任务中心下载。文件将在 %s 过期。</p>", html.EscapeString(report.Name), html.EscapeString(run.Artifact.FileName), html.EscapeString(expires))
	subject := "报表已生成：" + strings.NewReplacer("\r", " ", "\n", " ").Replace(report.Name)
	err := sendReportEmailWithTimeout(systemCtx, entry.Recipient, subject, body, deliveryTimeout, global.KMA_CONFIG.Email)
	finishDelivery(entry, err, true)
}

func sendReportEmailWithTimeout(ctx context.Context, to, subject, body string, timeout time.Duration, config systemConfig.Email) error {
	if timeout <= 0 {
		timeout = deliveryTimeout
	}
	from, err := mail.ParseAddress(config.From)
	if err != nil {
		return err
	}
	recipients, err := parseReportEmailRecipients(to)
	if err != nil {
		return err
	}

	message := email.NewEmail()
	if config.Nickname != "" {
		message.From = fmt.Sprintf("%s <%s>", config.Nickname, config.From)
	} else {
		message.From = config.From
	}
	message.To, message.Subject, message.HTML = recipients, subject, []byte(body)
	raw, err := message.Bytes()
	if err != nil {
		return err
	}

	hostAddr := fmt.Sprintf("%s:%d", config.Host, config.Port)
	connection, err := (&net.Dialer{Timeout: timeout}).DialContext(ctx, "tcp", hostAddr)
	if err != nil {
		return err
	}
	defer connection.Close()
	if err = connection.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}

	tlsConfig := &tls.Config{ServerName: config.Host}
	if config.IsSSL {
		tlsConnection := tls.Client(connection, tlsConfig)
		if err = tlsConnection.HandshakeContext(ctx); err != nil {
			return err
		}
		connection = tlsConnection
	}
	client, err := smtp.NewClient(connection, config.Host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err = client.Hello("localhost"); err != nil {
		return err
	}
	if !config.IsSSL {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err = client.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else {
			return errors.New("SMTP 服务未提供 STARTTLS，拒绝不安全投递")
		}
	}
	if ok, _ := client.Extension("AUTH"); ok {
		if err = client.Auth(reportEmailAuth(config)); err != nil {
			return err
		}
	}
	if err = client.Mail(from.Address); err != nil {
		return err
	}
	for _, recipient := range recipients {
		if err = client.Rcpt(recipient); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = writer.Write(raw); err != nil {
		_ = writer.Close()
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

func parseReportEmailRecipients(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	recipients := make([]string, 0, len(parts))
	for _, part := range parts {
		address, err := mail.ParseAddress(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		recipients = append(recipients, address.Address)
	}
	if len(recipients) == 0 {
		return nil, errors.New("必须指定至少一个收件人")
	}
	return recipients, nil
}

func reportEmailAuth(config systemConfig.Email) smtp.Auth {
	if config.IsLoginAuth {
		return &reportLoginAuth{username: config.From, password: config.Secret}
	}
	return smtp.PlainAuth("", config.From, config.Secret, config.Host)
}

type reportLoginAuth struct {
	username string
	password string
}

func (auth *reportLoginAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte{}, nil
}

func (auth *reportLoginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(string(fromServer)) {
	case "username:":
		return []byte(auth.username), nil
	case "password:":
		return []byte(auth.password), nil
	}
	prompt := strings.ToLower(string(fromServer))
	if strings.Contains(prompt, "username") || strings.Contains(prompt, "user") {
		return []byte(auth.username), nil
	}
	if strings.Contains(prompt, "password") || strings.Contains(prompt, "pass") {
		return []byte(auth.password), nil
	}
	return nil, nil
}

func finishDelivery(entry model.DeliveryLog, deliveryErr error, retryable bool) {
	updates := map[string]any{"lease_owner": "", "lease_until": nil}
	if deliveryErr == nil {
		now := time.Now().UTC()
		updates["status"], updates["sent_at"], updates["next_retry_at"], updates["error"] = deliveryStatusSuccess, now, nil, ""
	} else if retryable && entry.Attempt < maxDeliveryAttempts {
		updates["status"] = deliveryStatusQueued
		updates["next_retry_at"] = time.Now().UTC().Add(deliveryRetryDelay(entry.Attempt))
		updates["error"] = truncateString(deliveryErr.Error(), 1000)
	} else {
		updates["status"], updates["next_retry_at"], updates["error"] = deliveryStatusFailed, nil, truncateString(deliveryErr.Error(), 1000)
	}
	result := global.KMA_DB.WithContext(datascope.WithSystem(context.Background())).Model(&model.DeliveryLog{}).
		Where("id = ? AND status = ? AND lease_owner = ?", entry.ID, deliveryStatusRunning, entry.LeaseOwner).Updates(updates)
	if result.Error != nil {
		logger.Bg().Mod("report").Err(result.Error).Field("delivery_id", entry.ID).Error("更新报表邮件投递状态失败")
	}
	if deliveryErr != nil {
		logger.Bg().Mod("report").Err(deliveryErr).Field("delivery_id", entry.ID).Field("attempt", entry.Attempt).Warn("报表邮件投递失败")
	}
}

func deliveryRetryDelay(attempt int) time.Duration {
	delays := []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}
	index := attempt - 1
	if index < 0 {
		index = 0
	}
	if index >= len(delays) {
		index = len(delays) - 1
	}
	return delays[index]
}

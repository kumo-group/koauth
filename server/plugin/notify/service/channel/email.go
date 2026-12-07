package channel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
)

// Email 邮件通道。默认使用系统邮件配置，通道配置填了对应字段时按通道覆盖，
// 便于不同业务线走不同发件邮箱。
type Email struct{}

func init() { Register(new(Email)) }

func (c *Email) Code() string { return "email" }

func (c *Email) Validate(target Target, _ Settings) error {
	addr := strings.TrimSpace(target.Addr)
	if addr == "" {
		return errors.New("邮件接收人地址为空")
	}
	if _, err := mail.ParseAddress(addr); err != nil {
		return fmt.Errorf("邮件接收人地址非法: %w", err)
	}
	return nil
}

type smtpProfile struct {
	host        string
	port        int
	from        string
	nickname    string
	secret      string
	isSSL       bool
	isLoginAuth bool
}

func resolveSMTPProfile(settings Settings) (smtpProfile, error) {
	base := global.KMA_CONFIG.Email
	profile := smtpProfile{
		host:        base.Host,
		port:        base.Port,
		from:        base.From,
		nickname:    base.Nickname,
		secret:      base.Secret,
		isSSL:       base.IsSSL,
		isLoginAuth: base.IsLoginAuth,
	}
	// Endpoint 形如 smtp.example.com:465，用于按通道覆盖系统邮件服务器
	if endpoint := strings.TrimSpace(settings.Endpoint); endpoint != "" {
		host, portText, err := net.SplitHostPort(endpoint)
		if err != nil {
			return profile, fmt.Errorf("邮件通道 Endpoint 需为 host:port 形式: %w", err)
		}
		port, err := strconv.Atoi(portText)
		if err != nil || port <= 0 {
			return profile, errors.New("邮件通道 Endpoint 端口非法")
		}
		profile.host = host
		profile.port = port
		profile.isSSL = port == 465
	}
	if v := strings.TrimSpace(settings.AccessKeyID); v != "" {
		profile.from = v
	}
	if v := strings.TrimSpace(settings.AccessKeySecret); v != "" {
		profile.secret = v
	}
	if v := strings.TrimSpace(settings.SignName); v != "" {
		profile.nickname = v
	}
	if profile.host == "" || profile.port <= 0 {
		return profile, errors.New("系统邮件服务器未配置")
	}
	if _, err := mail.ParseAddress(profile.from); err != nil {
		return profile, fmt.Errorf("发件人地址非法: %w", err)
	}
	return profile, nil
}

func (c *Email) Send(ctx context.Context, target Target, settings Settings, content Content) error {
	profile, err := resolveSMTPProfile(settings)
	if err != nil {
		return err
	}
	timeout := settings.Policy.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	subject := sanitizeHeader(content.Title)
	body := content.Body
	if strings.TrimSpace(body) == "" {
		body = subject
	}
	message := buildMIMEMessage(profile, target.Addr, subject, body)

	done := make(chan error, 1)
	go func() { done <- deliverSMTP(profile, target.Addr, message, timeout) }()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err = <-done:
		return err
	}
}

func buildMIMEMessage(profile smtpProfile, to, subject, body string) []byte {
	fromHeader := profile.from
	if profile.nickname != "" {
		fromHeader = (&mail.Address{Name: profile.nickname, Address: profile.from}).String()
	}
	var builder strings.Builder
	builder.WriteString("From: " + fromHeader + "\r\n")
	builder.WriteString("To: " + sanitizeHeader(to) + "\r\n")
	builder.WriteString("Subject: " + encodeHeaderWord(subject) + "\r\n")
	builder.WriteString("MIME-Version: 1.0\r\n")
	builder.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	builder.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	builder.WriteString("\r\n")
	builder.WriteString(body)
	return []byte(builder.String())
}

func deliverSMTP(profile smtpProfile, to string, message []byte, timeout time.Duration) error {
	address := net.JoinHostPort(profile.host, strconv.Itoa(profile.port))
	dialer := &net.Dialer{Timeout: timeout}

	var conn net.Conn
	var err error
	if profile.isSSL {
		conn, err = tls.DialWithDialer(dialer, "tcp", address, &tls.Config{ServerName: profile.host})
	} else {
		conn, err = dialer.Dial("tcp", address)
	}
	if err != nil {
		return fmt.Errorf("连接邮件服务器失败: %w", err)
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))

	client, err := smtp.NewClient(conn, profile.host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("初始化 SMTP 会话失败: %w", err)
	}
	defer func() { _ = client.Close() }()

	if !profile.isSSL {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err = client.StartTLS(&tls.Config{ServerName: profile.host}); err != nil {
				return fmt.Errorf("STARTTLS 失败: %w", err)
			}
		}
	}
	if err = client.Auth(smtpAuth(profile)); err != nil {
		return fmt.Errorf("SMTP 认证失败: %w", err)
	}
	if err = client.Mail(profile.from); err != nil {
		return fmt.Errorf("设置发件人失败: %w", err)
	}
	if err = client.Rcpt(to); err != nil {
		return fmt.Errorf("设置收件人失败: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("开启邮件正文失败: %w", err)
	}
	if _, err = writer.Write(message); err != nil {
		_ = writer.Close()
		return fmt.Errorf("写入邮件正文失败: %w", err)
	}
	if err = writer.Close(); err != nil {
		return fmt.Errorf("提交邮件正文失败: %w", err)
	}
	return client.Quit()
}

func smtpAuth(profile smtpProfile) smtp.Auth {
	if profile.isLoginAuth {
		return &loginAuth{username: profile.from, password: profile.secret}
	}
	return smtp.PlainAuth("", profile.from, profile.secret, profile.host)
}

// loginAuth 适配 IBM、微软等只支持 AUTH LOGIN 的邮件服务器
type loginAuth struct {
	username string
	password string
}

func (a *loginAuth) Start(_ *smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", []byte(a.username), nil
}

func (a *loginAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(fromServer))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	default:
		return nil, fmt.Errorf("邮件服务器返回未知的认证质询: %s", string(fromServer))
	}
}

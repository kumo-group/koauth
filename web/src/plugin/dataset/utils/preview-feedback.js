export const resolveDatasetValidationFailure = (invalidFields = {}) => {
  const fieldNames = Object.keys(invalidFields || {})
  if (fieldNames.some((name) => name === 'name' || name === 'code')) {
    return {
      tab: 'basic',
      message: '请先完善“基本信息”中的名称和 Code'
    }
  }
  return {
    tab: '',
    message: '请先完善数据集配置中的必填项'
  }
}

export const formatDatasetPreviewSuccess = (result = {}) => {
  const rowCount = Array.isArray(result.rows) ? result.rows.length : 0
  return `测试完成，返回 ${rowCount} 行`
}

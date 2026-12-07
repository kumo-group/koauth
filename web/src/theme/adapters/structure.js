/**
 * 通过 <html> class 切换卡片模式。
 * （菜单风格已由 <g-menu> 的语义 token 驱动，不再需要 kma-menu--* 类。）
 * @param {{ settings: object }} context
 */
export const applyStructureTheme = ({ settings }) => {
  const html = document.documentElement

  html.classList.remove('kma-card--border', 'kma-card--shadow')
  html.classList.add(`kma-card--${settings.card.mode}`)
}


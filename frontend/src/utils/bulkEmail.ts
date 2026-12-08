import DOMPurify from 'dompurify'

const tags = ['div', 'p', 'span', 'h1', 'h2', 'h3', 'h4', 'br', 'hr', 'strong', 'b', 'em', 'i', 'u', 's', 'ul', 'ol', 'li', 'blockquote', 'a', 'pre', 'code']
const styleProperties = new Set(['color', 'background-color', 'font-size', 'font-weight', 'font-style', 'font-family', 'text-align', 'text-decoration', 'line-height', 'letter-spacing', 'padding', 'padding-top', 'padding-bottom', 'padding-left', 'padding-right', 'margin', 'margin-top', 'margin-bottom', 'margin-left', 'margin-right', 'border', 'border-left', 'border-top', 'border-bottom', 'border-color', 'border-radius', 'width', 'max-width', 'white-space'])

export function safeBulkEmailLink(value: string): boolean {
  if (/[\r\n\t]/.test(value) || value.includes('\0')) return false
  try {
    const url = new URL(value)
    return ((url.protocol === 'https:' || url.protocol === 'http:') && !!url.host) || (url.protocol === 'mailto:' && !!url.pathname)
  } catch { return false }
}

export function sanitizeBulkEmailHTML(value: string): string {
  const fragment = DOMPurify.sanitize(value, {
    ALLOWED_TAGS: tags, ALLOWED_ATTR: ['style', 'href'], ALLOW_DATA_ATTR: false,
    FORBID_CONTENTS: ['script', 'style', 'iframe', 'object', 'embed', 'template', 'svg', 'math', 'form', 'textarea', 'button', 'select', 'video', 'audio'],
    RETURN_DOM_FRAGMENT: true
  })
  if (!fragment) return ''
  fragment.querySelectorAll('*').forEach(element => {
    const safeStyle = (element.getAttribute('style') || '').split(';').flatMap(declaration => {
      const separator = declaration.indexOf(':')
      if (separator < 0) return []
      const property = declaration.slice(0, separator).trim().toLowerCase()
      const value = declaration.slice(separator + 1).trim()
      return styleProperties.has(property) && value.length <= 120 && /^[a-zA-Z0-9#.,()% \-]+$/.test(value) ? [`${property}:${value}`] : []
    }).join(';')
    element.removeAttribute('style')
    if (safeStyle) element.setAttribute('style', safeStyle)
    const link = element.getAttribute('href')
    element.removeAttribute('href')
    if (element.tagName === 'A' && link && safeBulkEmailLink(link)) {
      element.setAttribute('href', link)
      element.setAttribute('rel', 'noopener noreferrer')
    }
  })
  const container = document.createElement('div')
  container.append(fragment)
  return container.innerHTML
}

export function bulkEmailText(value: string): string {
  const container = document.createElement('div')
  container.innerHTML = sanitizeBulkEmailHTML(value)
  return (container.textContent || '').trim()
}

export function escapeBulkEmailText(value: string): string {
  const container = document.createElement('div')
  container.textContent = value
  return container.innerHTML
}

export function bulkEmailTemplate(style: string, heading: string, greeting: string, message: string, closing: string): string {
  const text = [heading, greeting, message, closing].map(escapeBulkEmailText)
  const content = `<p>${text[1]}</p><p>${text[2]}</p><p>${text[3]}</p>`
  switch (style) {
    case 'announcement': return `<div style="padding:24px;background-color:#eff6ff;border-radius:12px"><h2 style="color:#1d4ed8;font-size:24px;margin-top:0">${text[0]}</h2><div style="padding:20px;background-color:#ffffff;border-radius:8px">${content}</div></div>`
    case 'warm': return `<div style="padding:28px;background-color:#fff7ed;border-radius:12px"><h2 style="color:#c2410c;font-size:26px;margin-top:0">${text[0]}</h2><div style="color:#7c2d12">${content}</div></div>`
    case 'newsletter': return `<div style="padding:24px;border-top:6px solid #7c3aed;background-color:#faf5ff"><h2 style="color:#6d28d9;font-size:24px">${text[0]}</h2><blockquote style="margin:20px 0;padding:12px 20px;border-left:4px solid #a78bfa">${text[1]}</blockquote><p>${text[2]}</p><hr><p style="color:#6b7280">${text[3]}</p></div>`
    default: return `<div style="padding:24px;border-top:4px solid #0f766e;background-color:#ffffff"><h2 style="color:#115e59;font-size:24px;margin-top:0">${text[0]}</h2>${content}</div>`
  }
}

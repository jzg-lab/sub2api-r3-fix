// Only mount this document in a sandboxed iframe without allow-same-origin.
export function homeDocument(source: string): string {
  // A detached document keeps head/body attributes without loading assets in the host.
  const content = document.implementation.createHTMLDocument()
  content.documentElement.innerHTML = source
  for (const el of content.querySelectorAll('base, meta, link, iframe, frame, object, embed, script[src]')) {
    el.remove()
  }

  // srcdoc inherits the host policy, just like the manual quality preview.
  const nonce = document.querySelector<HTMLScriptElement>('script[nonce]')?.nonce || crypto.getRandomValues(new Uint32Array(4)).join('')
  for (const script of content.querySelectorAll('script')) script.setAttribute('nonce', nonce)
  const policy = `default-src 'none'; script-src 'nonce-${nonce}'; style-src 'unsafe-inline'; img-src data: blob: https:; font-src data:; base-uri 'none'; form-action 'none'`

  for (const link of content.querySelectorAll<HTMLAnchorElement>('a[href]')) {
    const href = link.getAttribute('href')?.trim()
    if (href?.startsWith('#')) {
      link.target = '_self'
      link.href = 'about:srcdoc' + href
    } else if (link.target === '_blank') {
      link.rel = 'noopener noreferrer'
    } else {
      link.target = '_top'
    }
  }

  const csp = content.createElement('meta')
  csp.httpEquiv = 'Content-Security-Policy'
  csp.content = policy
  content.head.prepend(csp)
  return `<!doctype html>${content.documentElement.outerHTML}`
}

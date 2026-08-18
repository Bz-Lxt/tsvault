package httpapi

const fallbackHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>tsvault</title>
<style>body{font-family:ui-sans-serif,system-ui;margin:32px;background:#0b1220;color:#e5eefc}
h1{font-size:22px}a{color:#7dd3fc}</style></head>
<body><h1>tsvault 运维页</h1>
<p><a href="/health">/health</a> · <a href="/v1/series">/v1/series</a> · <a href="/v1/rollup">/v1/rollup</a></p></body></html>`

// navHTML is the small link strip the index page renders when the embedded
// asset is unavailable (e.g. a stripped build).
const navHTML = `<p><a href="/health">/health</a> · <a href="/v1/series">/v1/series</a> · <a href="/v1/rollup">/v1/rollup</a></p>`

// titleHTML is the page title.
const titleHTML = "tsvault 运维页"

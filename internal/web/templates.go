package web

const indexTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light dark">
  <title>{{if .Query}}{{.Query}} · {{end}}{{.AppName}}</title>
  <link rel="search" type="application/opensearchdescription+xml" title="{{.AppName}}" href="/opensearch.xml">
  <style>
    :root {
      color-scheme: light dark;
      --bg: #f4f5f7;
      --fg: #1b1d21;
      --muted: #5c6370;
      --card: #ffffff;
      --border: #d8dbe2;
      --accent: #0b57d0;
      --accent-fg: #ffffff;
      --link: #0b57d0;
      --url: #0d6b3d;
      --shadow: 0 1px 2px rgba(16, 24, 40, 0.06);
    }
    @media (prefers-color-scheme: dark) {
      :root {
        --bg: #111318;
        --fg: #eceef2;
        --muted: #a0a7b4;
        --card: #1a1d24;
        --border: #2c313c;
        --accent: #8ab4f8;
        --accent-fg: #0b1220;
        --link: #8ab4f8;
        --url: #81c995;
        --shadow: none;
      }
    }
    * { box-sizing: border-box; }
    html, body { margin: 0; padding: 0; }
    body {
      font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
      background: var(--bg);
      color: var(--fg);
      line-height: 1.45;
      min-height: 100vh;
    }
    a { color: var(--link); }
    .wrap {
      width: min(42rem, 100%);
      margin: 0 auto;
      padding: 1.25rem 1rem 2.5rem;
    }
    header { margin-bottom: 1.25rem; }
    h1 {
      font-size: 1.35rem;
      font-weight: 650;
      margin: 0 0 0.35rem;
    }
    .lede { margin: 0; color: var(--muted); font-size: 0.95rem; }
    form {
      display: flex;
      gap: 0.5rem;
      margin: 1rem 0 1.25rem;
    }
    input[type="search"] {
      flex: 1;
      min-width: 0;
      font: inherit;
      font-size: 1rem;
      padding: 0.75rem 0.85rem;
      border: 1px solid var(--border);
      border-radius: 0.6rem;
      background: var(--card);
      color: var(--fg);
    }
    button {
      font: inherit;
      font-weight: 600;
      padding: 0.75rem 1rem;
      border: 0;
      border-radius: 0.6rem;
      background: var(--accent);
      color: var(--accent-fg);
      cursor: pointer;
    }
    .status { color: var(--muted); margin: 0 0 0.85rem; }
    .error { color: #b42318; }
    @media (prefers-color-scheme: dark) {
      .error { color: #f97066; }
    }
    ol.results {
      list-style: none;
      margin: 0;
      padding: 0;
      display: grid;
      gap: 0.75rem;
    }
    li.result {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 0.75rem;
      padding: 0.9rem 1rem;
      box-shadow: var(--shadow);
    }
    li.result h2 {
      font-size: 1.05rem;
      margin: 0 0 0.2rem;
      font-weight: 650;
    }
    li.result h2 a { text-decoration: none; }
    li.result h2 a:hover { text-decoration: underline; }
    .url {
      display: block;
      color: var(--url);
      font-size: 0.85rem;
      word-break: break-all;
      margin-bottom: 0.35rem;
    }
    .snippet { margin: 0; color: var(--fg); }
    .meta {
      margin: 0.45rem 0 0;
      color: var(--muted);
      font-size: 0.8rem;
    }
    footer {
      margin-top: 2rem;
      color: var(--muted);
      font-size: 0.8rem;
    }
    @media (max-width: 28rem) {
      form { flex-direction: column; }
      button { width: 100%; }
    }
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <h1>{{.AppName}}</h1>
      <p class="lede">Generic, fast, server-rendered search.</p>
    </header>
    <form method="get" action="/" role="search">
      <input type="search" name="q" value="{{.Query}}" placeholder="Search" aria-label="Search" autofocus>
      <button type="submit">Search</button>
    </form>
    {{if .Error}}
      <p class="status error">{{.Error}}</p>
    {{else if .Searched}}
      {{if .Results}}
        <p class="status">{{.ResultCount}} result{{if ne .ResultCount 1}}s{{end}} for “{{.Query}}”</p>
        <ol class="results">
          {{range .Results}}
          <li class="result">
            {{if linkableURL .URL}}
            <h2><a href="{{safeURL .URL}}" rel="noopener noreferrer">{{.Title}}</a></h2>
            {{else}}
            <h2>{{.Title}}</h2>
            {{end}}
            <span class="url">{{.URL}}</span>
            {{if .Snippet}}<p class="snippet">{{.Snippet}}</p>{{end}}
            {{if .Metadata}}
              <p class="meta">{{range sortedMeta .Metadata}}{{index . 0}}={{index . 1}} {{end}}</p>
            {{end}}
          </li>
          {{end}}
        </ol>
      {{else}}
        <p class="status">No results for “{{.Query}}”</p>
      {{end}}
    {{end}}
    <footer>Install this site as a Firefox search engine from the address bar.</footer>
  </div>
</body>
</html>
`

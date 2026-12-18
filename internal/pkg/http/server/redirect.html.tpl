<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="refresh" content="{{.Redirect.DelaySeconds}};url={{.TargetURL}}">
  <title>Redirecting</title>
  <style>
    html { color-scheme: light dark; }
    body { font: 1.125rem/1.6 system-ui, sans-serif; margin: 0; padding: 2rem; }
    main { max-width: 34rem; margin: 12vh auto 0; }
    h1 { font-size: 2rem; line-height: 1.15; }
    .message { white-space: pre-wrap; overflow-wrap: anywhere; }
  </style>
</head>
<body>
  <main>
    <h1>Redirecting</h1>
    {{if .Redirect.Message}}<p class="message">{{.Redirect.Message}}</p>{{end}}
    <p>If you're not redirected in {{.Redirect.DelaySeconds}} {{if eq .Redirect.DelaySeconds 1}}second{{else}}seconds{{end}},
      {{/* The service accepts only HTTP(S) URLs and html/template escapes the href. */}}
      {{/* nosemgrep: generic.html-templates.security.var-in-href.var-in-href */}}
      <a href="{{.TargetURL}}">click here</a>.</p>
  </main>
</body>
</html>

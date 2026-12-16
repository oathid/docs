{{- /* OathID: the link is an absolute URL. oathid/markdown-body.html adds the root of the version to a path that starts with "/", and a RelPermalink contains the version. */ -}}
{{- $link := .Get "link" -}}
{{- with .Page.GetPage (path.Join .Page.File.Dir (strings.TrimSuffix "/" $link)) -}}
  {{- with .OutputFormats.Get "markdown" }}{{ $link = .Permalink }}{{ end -}}
{{- end -}}
- [{{ .Get "title" }}]({{ $link }}){{ with .Get "subtitle" }}: {{ . }}{{ end }}

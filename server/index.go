package server

const indexHTML = `<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8">
<title>filebox</title>
<style>
body { font-family: sans-serif; max-width: 720px; margin: 2em auto; padding: 0 1em; }
table { border-collapse: collapse; width: 100%; }
th, td { text-align: left; padding: 0.4em 0.6em; border-bottom: 1px solid #ddd; }
form.upload { margin: 1em 0; }
.muted { color: #888; }
button.del { background: none; border: 1px solid #c33; color: #c33; cursor: pointer; padding: 0 0.4em; }
</style>
</head>
<body>
<h1>filebox</h1>

<form class="upload" method="POST" action="/files" enctype="multipart/form-data">
  <input type="file" name="file" required>
  <button type="submit">upload</button>
</form>

<table>
<thead><tr><th>nom</th><th>taille</th><th>date</th><th></th></tr></thead>
<tbody>
{{range .}}
<tr>
  <td><a href="/files/{{.Name}}">{{.Name}}</a></td>
  <td class="muted">{{.Size}}</td>
  <td class="muted">{{.CreatedAt.Format "2006-01-02 15:04"}}</td>
  <td><button class="del" onclick="del('{{.Name}}')">x</button></td>
</tr>
{{else}}
<tr><td colspan="4" class="muted">aucun fichier</td></tr>
{{end}}
</tbody>
</table>

<script>
function del(name) {
  if (!confirm('Supprimer ' + name + ' ?')) return;
  fetch('/files/' + encodeURIComponent(name), { method: 'DELETE' })
    .then(r => r.ok ? location.reload() : alert('failed: ' + r.status));
}
</script>
</body>
</html>
`

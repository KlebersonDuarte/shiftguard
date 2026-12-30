const http = require('http');

const PORT = Number(process.env.PORT) || 3100;

const page = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>ShiftGuard sample</title></head>
<body><h1>ShiftGuard sample app</h1>
<p>Minimal target for the OWASP ZAP baseline (DAST) stage.</p></body>
</html>`;

const server = http.createServer((req, res) => {
  if (req.url === '/health') {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end('{"status":"ok"}');
    return;
  }
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end(page);
});

server.listen(PORT, () => {
  console.log(`sample app listening on http://localhost:${PORT}`);
});

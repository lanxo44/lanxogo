import asyncio, json, os
from http.server import HTTPServer, BaseHTTPRequestHandler
from urllib.parse import urlparse, parse_qs
from shopify_api_manager import check_shopify_card

class H(BaseHTTPRequestHandler):
    def do_GET(self):
        p = parse_qs(urlparse(self.path).query)
        cc = p.get('cc', [''])[0]
        site = p.get('site', [''])[0]
        proxy = p.get('proxy', [''])[0]
        if not cc:
            self.send_response(400); self.end_headers()
            self.wfile.write(b'{"error":"Missing cc"}'); return
        r = asyncio.run(check_shopify_card(site, cc, proxy))
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.end_headers()
        self.wfile.write(json.dumps(r).encode())

HTTPServer(('0.0.0.0', int(os.environ.get('PORT', 8080))), H).serve_forever()
"""Stands in for the Home Assistant Supervisor API when testing the image."""
import json
import os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

with open(os.environ["OPTIONS"]) as f:
    OPTIONS = json.load(f)


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        data = {}
        if self.path == "/addons/self/options/config":
            data = OPTIONS
        elif self.path == "/network/info":
            # "ha banner" waits until this lists an interface.
            address = {"address": ["192.0.2.2/24"]}
            data = {"interfaces": [{"interface": "eth0", "primary": True, "ipv4": address, "ipv6": address}]}
        elif self.path.endswith("/info"):
            data = {"network": {"22/tcp": 2222}, "ingress_port": 8099, "options": OPTIONS}
        body = json.dumps({"result": "ok", "data": data}).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(body)


ThreadingHTTPServer(("0.0.0.0", 80), Handler).serve_forever()

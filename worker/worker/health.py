import threading
from wsgiref.simple_server import WSGIRequestHandler, make_server

from prometheus_client import make_wsgi_app


class _Quiet(WSGIRequestHandler):
    def log_message(self, *args):  # probes every few seconds would flood the log
        pass


# pattern: Health endpoints · 001/T4 · docs/dev/patterns.md#health-endpoints
def serve(port: int, ready):
    """Serves /healthz, /readyz (ready() returns None or an error text) and /metrics in a background thread."""
    metrics = make_wsgi_app()

    def app(environ, start):
        path = environ["PATH_INFO"]
        if path == "/metrics":
            return metrics(environ, start)
        if path not in ("/healthz", "/readyz"):
            start("404 Not Found", [("Content-Type", "text/plain")])
            return [b"not found\n"]
        err = ready() if path == "/readyz" else None
        start("503 Service Unavailable" if err else "200 OK", [("Content-Type", "text/plain")])
        return [(err or "ok").encode() + b"\n"]

    server = make_server("", port, app, handler_class=_Quiet)
    threading.Thread(target=server.serve_forever, daemon=True).start()

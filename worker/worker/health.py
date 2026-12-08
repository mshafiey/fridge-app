import threading
from socketserver import ThreadingMixIn
from wsgiref.simple_server import WSGIRequestHandler, WSGIServer, make_server

from prometheus_client import make_wsgi_app


class _Threaded(ThreadingMixIn, WSGIServer):  # a slow /readyz must not hold up /healthz and /metrics
    daemon_threads = True


class _Quiet(WSGIRequestHandler):
    def log_message(self, *args):  # probes every few seconds would flood the log
        pass


# pattern: Health endpoints · 001/T4 · docs/dev/patterns.md#health-endpoints
def serve(port: int, alive, ready):
    """Serves /healthz, /readyz and /metrics in a background thread.
    alive() and ready() return None when fine, else an error text."""
    metrics = make_wsgi_app()

    def app(environ, start):
        path = environ["PATH_INFO"]
        if path == "/metrics":
            return metrics(environ, start)
        if path not in ("/healthz", "/readyz"):
            start("404 Not Found", [("Content-Type", "text/plain")])
            return [b"not found\n"]
        err = ready() if path == "/readyz" else alive()
        start("503 Service Unavailable" if err else "200 OK", [("Content-Type", "text/plain")])
        return [(err or "ok").encode() + b"\n"]

    server = make_server("", port, app, server_class=_Threaded, handler_class=_Quiet)
    threading.Thread(target=server.serve_forever, daemon=True).start()

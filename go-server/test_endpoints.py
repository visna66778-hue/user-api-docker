"""Check the documented API methods using only Python's standard library."""

from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


BASE_URL = "http://localhost:8080"
CHECKS = (
    ("POST", "/adduser", b"{}", "application/json", {400}),
    ("GET", "/adduser", None, None, {405}),
    ("GET", "/user/1", None, None, {200, 404}),
    ("POST", "/user/1", None, None, {405}),
    ("GET", "/activate/1", None, None, {200}),
    ("POST", "/activate/2", None, None, {405}),
    ("GET", "/activate/2", None, None, {200}),
    ("GET", "/slow", None, None, {200}),
    ("POST", "/slow", None, None, {405}),
    ("GET", "/wrong", None, None, {200}),
    ("POST", "/wrong", None, None, {405}),
)


def check(method, path, data, content_type, expected):
    headers = {"Content-Type": content_type} if content_type else {}
    request = Request(BASE_URL + path, data=data, headers=headers, method=method)
    try:
        with urlopen(request, timeout=10) as response:
            status = response.status
            body = response.read().decode("utf-8", errors="replace")
    except HTTPError as error:
        status = error.code
        body = error.read().decode("utf-8", errors="replace")
    except URLError as error:
        return False, f"{method} {path}: request failed: {error.reason}"

    outcome = "OK" if status in expected else "UNEXPECTED"
    return status in expected, f"{method} {path}: HTTP {status} [{outcome}] {body}"


def main():
    failed = False
    for method, path, data, content_type, expected in CHECKS:
        ok, result = check(method, path, data, content_type, expected)
        print(result)
        failed |= not ok
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())

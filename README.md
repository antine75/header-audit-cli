# header-audit-cli

`header-audit-cli` evaluates a fixed rubric of six HTTP security headers for each URL in a plain-text list. The tool is aimed at archive and mirror inventories where a small, repeatable score is more useful than a browser report.

## Quick start

```sh
git clone https://github.com/antine75/header-audit-cli
cd header-audit-cli
go build -o hadit .
./hadit urls.txt --min-score 3
```

The input file accepts one URL per line. Blank lines and lines beginning with `#` are ignored.

```text
# urls.txt
https://archive.test
https://mirror.test/index.html
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--min-score` | `0` | Lowest passing score, from 0 to 6. |
| `--timeout` | `10s` | Timeout for each HTTP request. |
| `--json` | `false` | Emit machine-readable results. |
| `--show-missing` | `false` | Print the headers that failed the rubric. |

## Sample output

```text
SCORE STATUS URL
4/6   ok     https://archive.test
2/6   low    https://mirror.test/index.html
      missing: content-security-policy, permissions-policy
```

## Rubric

Each header contributes one point. The current checks are HSTS with a `max-age` directive, CSP with `default-src` or `script-src`, `X-Content-Type-Options: nosniff`, `X-Frame-Options` set to `DENY` or `SAMEORIGIN`, a non-empty `Referrer-Policy`, and a non-empty `Permissions-Policy`.

Redirects are followed by the HTTP client, so the score reflects the final response headers rather than the first hop.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Every URL met the minimum score. |
| `1` | At least one URL scored below the minimum or failed to fetch. |
| `2` | Invalid flags, unreadable input, or no URLs. |

## Tests

```sh
go test ./...
```

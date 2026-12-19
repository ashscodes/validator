## Configuration example

From this directory, run:

```sh
PORT=8080 TIMEOUT=5s LOG_LEVEL=info go run .
```

All three variables are required. `PORT` must be between 1 and 65535; `TIMEOUT` must be a Go duration such as `5s` or `2m`; and `LOG_LEVEL` must be `debug`, `info`, `warn`, or `error`.

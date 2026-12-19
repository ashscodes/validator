## Employee example

Run the validation-only HTTP example from this directory:

```sh
go run .
```

In another terminal:

```sh
curl -i http://127.0.0.1:8080/employees \
  -H 'Content-Type: application/json' \
  -d '{"name":"Sam","email":"sam@example.com","age":25,"join_date":"2026-01-01","active":true}'
```

A valid request returns `204 No Content`; no employee is stored. The example requires a name and email, an age of at least 18, and a join date in `YYYY-MM-DD` format. It checks email presence, not email format.

The `active` field is required. JSON `false` is valid and is different from a
missing or `null` value.

An employee under 18 is rejected:

```sh
curl -i http://127.0.0.1:8080/employees \
  -H 'Content-Type: application/json' \
  -d '{"name":"Sam","email":"sam@example.com","age":17,"join_date":"2026-01-01","active":true}'
```

The response is `400 Bad Request` with `invalid employee data`.

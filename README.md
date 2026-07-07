# url-shortener

A REST API that converts long URLs into short ones. Use the short link to redirect to the original URL.

## Tech Stack

- Go 1.25
- Chi — HTTP router
- PostgreSQL — database
- pgx — PostgreSQL driver

## Getting Started

1. Clone the repository
2. Create a `.env` file in the root directory:

```
DATABASE_URL=your_connection_string
```

3. Create the database table:

```sql
CREATE TABLE urls (
    id        SERIAL PRIMARY KEY,
    url       TEXT NOT NULL,
    url_short TEXT NOT NULL
);
```

4. Run the server:

```
go run main.go
```

## API Endpoints

| Method | URL      | Description                          |
|--------|----------|--------------------------------------|
| POST   | /shorten | Convert a long URL into a short code |
| GET    | /{code}  | Redirect to the original URL by code |

## Usage

**Shorten a URL:**

```
POST /shorten
Content-Type: application/json

{
    "url": "https://example.com/very/long/url"
}
```

Response:
```json
{
    "your shortened url:": "aB3xKp"
}
```

**Use the short link:**

```
GET /aB3xKp
```

Redirects to `https://example.com/very/long/url`

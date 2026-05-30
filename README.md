# Summary Generator

A simple Go service that receives Markdown text and returns a downloadable generated file.

## Usage

Run the server:

```sh
go run .
```

## API

Available API endpoints:

### Generate

```http
POST /generate
Content-Type: application/json
```

Receives Markdown text and creates a generated file.

Request body:

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `text` | string | Yes | Markdown text content |
| `format` | string | Yes | `pdf`, `md` |
| `filename` | string | No | Custom download filename |

Example:

```json
{
  "text": "# Hello, World!",
  "format": "pdf",
  "filename": "summary"
}
```

The response returns a download URL:

```json
{
  "success": true,
  "message": "Data generated successfully",
  "data": "http://127.0.0.1:3000/download/..."
}
```

`filename` is optional.

### Download

```http
GET /download/:value
```

Downloads a generated file.

The `value` parameter is returned from the `/generate` response URL.

## Configuration

Create a `.env` file if needed:

```env
APP_PORT=3000
APP_URL=http://127.0.0.1:3000
```

## Test

```sh
go test ./...
```

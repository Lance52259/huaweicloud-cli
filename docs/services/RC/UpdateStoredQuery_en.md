# UpdateStoredQuery

Update Resource Query Language

- Service: RC (RC)
- API Version: v1
- Request: `PUT /v1/resource-center/stored-queries/{{query_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --query_id
    required    string    path    Query ID
  --expression
    required    string    body    ResourceQL expression
  --name
    required    string    body    ResourceQL name
  --description
    optional    string    body    ResourceQL description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RC UpdateStoredQuery --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC UpdateStoredQuery --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "expression": "string",
    "name": "string"
  },
  "path": {
    "query_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RC UpdateStoredQuery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ResourceQL ID
  name
    string    ResourceQL name
  description
    string    ResourceQL description
  expression
    string    ResourceQL expression
  created
    string    ResourceQL creation time
  updated
    string    ResourceQL update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created": "string",
  "description": "string",
  "expression": "string",
  "id": "string",
  "name": "string",
  "updated": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

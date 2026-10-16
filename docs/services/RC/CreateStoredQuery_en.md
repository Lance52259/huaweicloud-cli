# CreateStoredQuery

Create Resource Query Language

- Service: RC (RC)
- API Version: v1
- Request: `POST /v1/resource-center/stored-queries`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --expression
    required    string    body    ResourceQL expression
  --name
    required    string    body    ResourceQL name
  --description
    optional    string    body    ResourceQL description
```

## Examples

```bash
hcloud RC CreateStoredQuery --cli-profile=profileName --expression=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  created
    string    ResourceQL creation time
  description
    string    ResourceQL description
  expression
    string    ResourceQL expression
  id
    string    ResourceQL ID
  name
    string    ResourceQL name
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

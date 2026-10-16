# UpdateHttpReferenceTable

This API is used to update a reference table.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/reference-table/{{table_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --table_id
    required    string    path    ID of the referenced table
  --name
    required    string    body    Reference table name
  --type
    required    string    body    Reference table type. The value can be url, params, ip, cookie, referer, user-agent, header, response_code, response_header or response_body.
  --values.[N]
    required    array<string>    body    Value of the reference table
  --description
    optional    string    body    Reference table description. The value contains a maximum of 128 characters.
```

## Examples

1. Run `hcloud EdgeSec UpdateHttpReferenceTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpReferenceTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value",
    "values": [
      {}
    ]
  },
  "path": {
    "table_id": "value"
  }
}
```

```bash
hcloud EdgeSec UpdateHttpReferenceTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Reference table description
  id
    string    ID of the referenced table
  name
    string    Reference table name
  producer
    integer    Source
  timestamp
    integer    Reference table timestamp
  type
    string    Reference table type
  values
    array    Value of the reference table
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "string",
  "id": "string",
  "name": "string",
  "producer": 0,
  "timestamp": 0,
  "type": "string",
  "values": [
    "string"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

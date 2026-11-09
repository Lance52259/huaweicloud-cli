# UpdateHttpReferenceTable

This API is used to update a reference table.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/reference-table/{{table_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpReferenceTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpReferenceTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "type": "string",
    "values": [
      {}
    ]
  },
  "path": {
    "table_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec UpdateHttpReferenceTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the referenced table
  name
    string    Reference table name
  type
    string    Reference table type
  description
    string    Reference table description
  timestamp
    integer    Reference table timestamp
  values.[N]
    array<string>    Value of the reference table
  producer
    integer    Source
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

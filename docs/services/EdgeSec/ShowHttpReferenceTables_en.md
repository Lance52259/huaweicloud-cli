# ShowHttpReferenceTables

This API is used to query the reference table list.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/reference-table`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    ID of the enterprise project. It can be obtained by calling the ListEnterpriseProject API of EPS.
  --name
    optional    string    query    Fuzzy query of the reference table name
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Number of records on each page, which is required for pagination query
```

## Examples

1. Run `hcloud EdgeSec ShowHttpReferenceTables --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpReferenceTables --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud EdgeSec ShowHttpReferenceTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items
    array    Reference table list
  items.description
    string    Reference table description
  items.id
    string    ID of the referenced table
  items.name
    string    Reference table name
  items.producer
    integer    Source
  items.timestamp
    integer    Reference table timestamp
  items.type
    string    Reference table type
  items.values
    array    Value of the reference table
  total
    integer    Number of referenced tables
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 0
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

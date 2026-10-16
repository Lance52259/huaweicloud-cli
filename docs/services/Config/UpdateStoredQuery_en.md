# UpdateStoredQuery

Update Resource Query Language

- Service: Config (Config)
- API Version: v1
- Request: `PUT /v1/resource-manager/domains/{{domain_id}}/stored-queries/{{query_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --query_id
    required    string    path    Specifies query ID.
  --expression
    required    string    body    Specifies the ResourceQL expression.
  --name
    required    string    body    Specifies the ResourceQL name.
  --description
    optional    string    body    Specifies the ResourceQL description.
  --type
    optional    string    body    Indicates a customized query type. The options are account and aggregator.
```

## Examples

1. Run `hcloud Config UpdateStoredQuery --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config UpdateStoredQuery --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "expression": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "domain_id": "value",
    "query_id": "value"
  }
}
```

```bash
hcloud Config UpdateStoredQuery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  created
    string    Specifies the ResourceQL creation time.
  description
    string    Specifies the ResourceQL description.
  expression
    string    Specifies the ResourceQL expression.
  id
    string    ResourceQL ID
  name
    string    Specifies the ResourceQL name.
  type
    string    Indicates a customized query type. The options are account and aggregator.
  updated
    string    Specifies the time when ResourceQL is updated.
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
  "type": "account",
  "updated": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

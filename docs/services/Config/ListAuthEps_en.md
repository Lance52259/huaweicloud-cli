# ListAuthEps

Returns a list of enterprise project

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/enterprise-projects-by-action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --auth_action
    required    string    query    action of the auth
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --offset
    optional    integer    query    Specifies the pagination offset.
```

## Examples

1. Run `hcloud Config ListAuthEps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ListAuthEps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "auth_action": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Config ListAuthEps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enterprise_projects
    array    Specifies the enterprise project list.
  total_count
    integer    Specifies the total number of enterprise project IDs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise_projects": [
    "string"
  ],
  "total_count": 0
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

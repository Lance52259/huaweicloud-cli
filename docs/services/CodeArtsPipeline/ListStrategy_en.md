# ListStrategy

List Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/tenant/rule-sets/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Tenant ID
  --include_tenant_rule_set
    required    boolean    query    Does this rule set include the current tenant's rule set
  --limit
    required    integer    query    Number of entries per page.
  --offset
    required    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --cloud_project_id
    optional    string    query    Project ID
  --is_valid
    optional    boolean    query    Valid or Not
  --name
    optional    string    query    Rule set name, which is used for fuzzy query.
  --type
    optional    string    query    Rule Set Type
```

## Examples

1. Run `hcloud CodeArtsPipeline ListStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_project_id": "value",
    "include_tenant_rule_set": true,
    "is_valid": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "id": "30782f30c92e4c1dbc3c596075970d67",
      "is_public": false,
      "is_valid": true,
      "level": "tenant",
      "name": "DJtest-apitest-rKaG",
      "operate_time": 1692695390000,
      "operator": "devcloud_xxxx",
      "version": "67e915e472554f719abe513c28728d9f"
    },
    {
      "id": "4f5fb96022974a2781174584f799d8c2",
      "is_public": false,
      "is_valid": true,
      "level": "tenant",
      "name": "DJtest-apitest-S190",
      "operate_time": 1692695390000,
      "operator": "devcloud_xxxx",
      "version": "61ebfef577c34406b5647ac1d83e7bb8"
    }
  ],
  "total": 333
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

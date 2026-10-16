# ListProjectStrategy

List Project Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rule-sets/query`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --include_tenant_rule_set
    required    boolean    query    Does this rule set include the current tenant's rule set
  --limit
    required    integer    query    Number of entries per page
  --offset
    required    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --is_valid
    optional    boolean    query    Valid or Not
  --name
    optional    string    query    Rule set name, which is used for fuzzy query.
  --type
    optional    string    query    Rule Set Type
```

## Examples

1. Run `hcloud CodeArtsPipeline ListProjectStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListProjectStrategy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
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
hcloud CodeArtsPipeline ListProjectStrategy --cli-profile=profileName --cli-jsonInput=request.json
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
      "id": "98183e0e70634f4d99da7dc549496652",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "CreateStrategy-20230915203425",
      "operate_time": 1694781278000,
      "operator": "devcloud_xxxx",
      "version": "82ed35e3ecd041ebace8d62347042368"
    },
    {
      "id": "becbd00aa13147c6a226283a4bad57e0",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "CreateStrategy-20230817183223",
      "operate_time": 1693900336000,
      "operator": "devcloud_xxxx",
      "version": "e3cc0a3df511486ea36bdcb46df724f8"
    },
    {
      "id": "52b24f9add844832a2af11f2e760c730",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "codecheck-copy",
      "operate_time": 1693900325000,
      "operator": "devcloud_xxxx",
      "version": "a2e50e1972f348e0838679eabe0b4467"
    },
    {
      "id": "d899845c2eff4fa18860fa4b31c5ee31",
      "is_public": false,
      "is_valid": true,
      "level": "project",
      "name": "codecheck",
      "operate_time": 1693300726000,
      "operator": "devcloud_xxxx",
      "version": "20f79c6ff8844f5391882d7b3497761b"
    }
  ],
  "total": 4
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

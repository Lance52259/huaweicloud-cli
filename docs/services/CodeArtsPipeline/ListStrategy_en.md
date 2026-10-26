# ListStrategy

List Strategy

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/tenant/rule-sets/query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListStrategy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListStrategy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

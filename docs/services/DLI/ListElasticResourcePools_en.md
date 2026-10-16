# ListElasticResourcePools

This API is used to querying all elastic resource pools.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/elastic-resource-pools`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The default value is 100.
  --name
    optional    string    query    Fuzzy match based on the elastic resource pool name.
  --offset
    optional    integer    query    The default value is 0.
  --status
    optional    string    query    Status of an elastic resource pool.
  --tags
    optional    string    query    Filtering tags for query.
```

## Examples

1. Run `hcloud DLI ListElasticResourcePools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListElasticResourcePools --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DLI ListElasticResourcePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "elastic_resource_pools": [
    {
      "actual_cu": 0,
      "charging_mode": 1,
      "cidr_in_vpc": "172.16.0.0/12",
      "create_time": 1624366266826,
      "current_cu": 64,
      "description": "",
      "elastic_resource_pool_name": "elastic_pool_0622_10",
      "enterprise_project_id": "0",
      "fail_reason": "",
      "ipv6_cidr_in_subnet": "2001:db8:0:1::/64",
      "ipv6_enable": true,
      "max_cu": 0,
      "min_cu": 0,
      "owner": "ei_dlics_d00352431",
      "prepay_cu": 0,
      "resource_id": "ecc98d89-3fd1-4dec-b572-aa6e2ef82391",
      "status": "AVAILABLE"
    },
    {
      "actual_cu": 0,
      "charging_mode": 1,
      "cidr_in_vpc": "172.16.0.0/12",
      "create_time": 1624353878084,
      "description": "test",
      "elastic_resource_pool_name": "elastic_pool_0622_0",
      "enterprise_project_id": "0",
      "fail_reason": "",
      "ipv6_cidr_in_subnet": "2001:db8:0:1::/64",
      "ipv6_enable": true,
      "max_cu": 684,
      "min_cu": 0,
      "owner": "ei_dlics_d00352431",
      "prepay_cu": 0,
      "resource_id": "ecc98d89-3fd1-4dec-b572-aa6e2ef82391",
      "status": "AVAILABLE"
    }
  ],
  "is_success": true,
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Exception thrown in awaitResult: "
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

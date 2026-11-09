# ListElasticResourcePools

This API is used to querying all elastic resource pools.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/elastic-resource-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI ListElasticResourcePools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ListElasticResourcePools --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI ListElasticResourcePools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Quantity
  elastic_resource_pools.[N].actual_cu
    integer    Actual CUs.
  elastic_resource_pools.[N].charging_mode
    integer    Billing mode
  elastic_resource_pools.[N].cidr_in_vpc
    string    Subnet.
  elastic_resource_pools.[N].create_time
    integer    Created
  elastic_resource_pools.[N].current_cu
    integer    Current CUs.
  elastic_resource_pools.[N].description
    string    Resource pool description.
  elastic_resource_pools.[N].elastic_resource_pool_name
    string    Resource pool name.
  elastic_resource_pools.[N].enterprise_project_id
    string    Enterprise project ID.
  elastic_resource_pools.[N].fail_reason
    string    Failure cause.
  elastic_resource_pools.[N].id
    integer    Id of resource pool
  elastic_resource_pools.[N].ipv6_cidr_in_subnet
    string    IPv6 subnet segment
  elastic_resource_pools.[N].ipv6_enable
    boolean    enable IPv6
  elastic_resource_pools.[N].label.{*}
    string    Specifies the elastic resource pool attribute field. The resource pool of the standard edition is used by default. {"spec":"basic"} indicates the basic edition resource pool. {"billing_spec_code":"developer"}: indicates the developer resource pool. Currently, other attribute settings are not supported.
  elastic_resource_pools.[N].manager
    string    Elastic resource pool type
  elastic_resource_pools.[N].max_cu
    integer    Maximum CUs.
  elastic_resource_pools.[N].min_cu
    integer    Minimum CUs.
  elastic_resource_pools.[N].owner
    string    Username
  elastic_resource_pools.[N].prepay_cu
    integer    Prepaid CUs.
  elastic_resource_pools.[N].queues.[N]
    array<string>    -
  elastic_resource_pools.[N].resource_id
    string    Resource ID.
  elastic_resource_pools.[N].status
    string    Status
  elastic_resource_pools.[N].update_time
    integer    Update time.
  is_success
    boolean    Whether the operation is successful.
  message
    string    Message
```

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

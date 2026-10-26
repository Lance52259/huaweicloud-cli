# ListPools

This API is used to obtain the DSS storage pools requested by a tenant. Filter query and pagination query are supported.

- Service: DSS (DSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/pools/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    The maximum number of query results that can be returned. 
    
    The value ranges from **1** to **1000**, and the default value is **1000**. The returned value cannot exceed this limit.
  --name
    optional    string    query    The storage pool name.
  --offset
    optional    integer    query    The start address of the pagination query (query offset). All storage pools after this offset are queried. The value must be a positive integer or **0**.
  --status
    optional    string    query    The storage pool status, which can be **available**, **deploying**, or **extending**.
  --usage
    optional    boolean    query    Whether capacity information of the storage pool is returned. The value can be **true** (returns capacity information) or **false** (does not return capacity information). The default value is **false**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSS ListPools --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSS ListPools --skeleton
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
    "usage": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSS ListPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The number of storage pools.
  pools.[N].name
    string    The storage pool name.
  pools.[N].id
    string    The storage pool ID.
  pools.[N].project_id
    string    The ID of the belonging project.
  pools.[N].capacity
    integer    The requested storage pool capacity, in GB.
  pools.[N].type
    string    The storage pool type. 
    
    **SAS**: high I/O storage pool 
    **SSD**: ultra-high I/O storage pool
  pools.[N].status
    string    The storage pool status. For details, see [DSS Storage Pool Status](https://support.huaweicloud.com/en-us/api-dss/dss_02_0023.html).
  pools.[N].availability_zone
    string    The AZ where the storage pool resides.
  pools.[N].created_at
    string    The time when the storage pool was created.
  pools.[N].total_capacity_gb
    integer    The total capacity.
  pools.[N].used_capacity_gb
    integer    The used capacity.
  pools.[N].provisioned_capacity_gb
    integer    The allocated capacity.
  pools.[N].max_over_subscription_ratio
    number    The overcommitment ratio.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "pools": [
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "max_over_subscription_ratio": 1,
      "name": "dedicatedStorage01",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "provisioned_capacity_gb": 700,
      "status": "available",
      "total_capacity_gb": 850,
      "type": "SSD",
      "used_capacity_gb": 300
    },
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "6edbc2f4-1507-44f8-ac0d-eed1d2608d38",
      "max_over_subscription_ratio": 1,
      "name": "dedicatedStorage02",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "provisioned_capacity_gb": 700,
      "status": "available",
      "total_capacity_gb": 850,
      "type": "SSD",
      "used_capacity_gb": 300
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListMonitoredObjects

This API is used to query the monitored objects on primary dimensions **dcs_instance_id** and **dcs_memcached_instance_id**.


- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dims/monitored-objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim_name
    required    string    query    Primary dimension ID, which can be **dcs_instance_id** or **dcs_memcached_instance_id**.
  --limit
    optional    integer    query    Number of records displayed per page.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud DCS ListMonitoredObjects --cli-profile=profileName --project_id=value --dim_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  router.[N]
    array<string>    Route of the specified dimension. If the dimension is the primary dimension, the array contains the ID of the primary dimension.
  children.[N].dim_name
    string    Dimension name. Options: **dcs_instance_id**, **dcs_cluster_redis_node**, **dcs_cluster_proxy_node**, and **dcs_memcached_instance_id**.
  children.[N].dim_route
    string    Dimension route. Format: *Dimension name,Sub-dimension name*. For example, if **dim_name** is **dcs_cluster_redis_node**, the value of **dim_route** is **dcs_instance_id,dcs_cluster_redis_node**.
  instances.[N].dcs_instance_id
    string    ID of the monitored object, which is the instance ID.
  instances.[N].name
    string    Name of the monitored object, which is the instance name.
  instances.[N].status
    string    Status of the monitored object, which is the instance status.
  total
    integer    Total number of monitored objects on the primary dimension.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "children": [
    {
      "dim_name": "dcs_cluster_redis_node",
      "dim_route": "dcs_instance_id,dcs_cluster_redis_node"
    },
    {
      "dim_name": "dcs_cluster_proxy_node",
      "dim_route": "dcs_instance_id,dcs_cluster_proxy_node"
    }
  ],
  "instances": [
    {
      "dcs_instance_id": "fe909c47-8990-44a0-9154-d0a1e95e78fe",
      "name": "dcs-redis-single-node",
      "status": "RUNNING"
    },
    {
      "dcs_instance_id": "877e5ae3-482e-4c38-88a0-030a0fa6f399",
      "name": "dcs-redis-master-standby",
      "status": "RUNNING"
    },
    {
      "dcs_instance_id": "448ee851-1366-47f2-913a-e21032e690c4",
      "name": "dcs-proxy-cluster",
      "status": "RUNNING"
    }
  ],
  "router": [
    "dcs_instance_id"
  ],
  "total": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

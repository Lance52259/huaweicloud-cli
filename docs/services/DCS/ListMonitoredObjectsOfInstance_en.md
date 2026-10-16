# ListMonitoredObjectsOfInstance

This API is used to query the monitored objects on secondary dimensions under primary dimension **dcs_instance_id**.


- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dims/monitored-objects/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of the monitored object on the primary dimension, which is the instance ID.
  --dim_name
    required    string    query    ID of the primary dimension, which can be **dcs_instance_id**.
```

## Examples

```bash
hcloud DCS ListMonitoredObjectsOfInstance --cli-profile=profileName --project_id=value --instance_id=value --dim_name=value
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
  dcs_cluster_redis_node.[N].dcs_instance_id
    string    ID of the monitored object, which is the node ID.
  dcs_cluster_redis_node.[N].name
    string    Name of the monitored object, which is the node IP address.
  dcs_cluster_redis_node.[N].dcs_cluster_redis_node
    string    ID of the monitored object on the **dcs_cluster_redis_node** dimension.
  dcs_cluster_redis_node.[N].status
    string    Status of the monitored object, which is the node status.
  dcs_cluster_proxy_node.[N].dcs_instance_id
    string    ID of the monitored object, which is the node ID.
  dcs_cluster_proxy_node.[N].name
    string    Name of the monitored object, which is the node IP address.
  dcs_cluster_proxy_node.[N].dcs_cluster_proxy_node
    string    ID of the monitored object on the **dcs_cluster_proxy_node** dimension.
  dcs_cluster_proxy_node.[N].status
    string    Status of the monitored object, which is the node status.
  dcs_cluster_proxy2_node.[N].dcs_instance_id
    string    ID of the monitored object, which is the node ID.
  dcs_cluster_proxy2_node.[N].name
    string    Name of the monitored object, which is the node IP address.
  dcs_cluster_proxy2_node.[N].dcs_cluster_proxy2_node
    string    ID of the monitored object on the **dcs_cluster_proxy2_node** dimension.
  dcs_cluster_proxy2_node.[N].status
    string    Status of the monitored object, which is the node status.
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
    }
  ],
  "dcs_cluster_redis_node": [
    {
      "dcs_cluster_redis_node": "b1f4aa9e4dae50888e58c9caecdfc108",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.145",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "e0e10e489a73487147928167396474bc",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.199",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "e797c3ba8bee782e25cdd4a90eb00517",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.243",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "d810fb44f9f7a359e000cf277a824c43",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.164",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "f25c37a4654d50b07e629fc2adfba60f",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.95",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "da5149a20dc7caf35587e4d2433fe452",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.51",
      "status": "RUNNING"
    }
  ],
  "instances": [
    {
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "dcs-test001",
      "status": "RUNNING"
    }
  ],
  "router": [
    "dcs_instance_id"
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

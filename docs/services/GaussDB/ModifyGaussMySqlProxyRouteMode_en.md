# ModifyGaussMySqlProxyRouteMode

This API is used to change the routing policy of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/route-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --route_mode
    required    integer    body    Routing policy of the proxy instance.
    
    Value:
    - **0**: weighted
    - **1**: load balancing (The primary node does not process read requests.)
    - **2**: load balancing (The primary node processes read requests.)
  --master_weight
    optional    integer    body    Read weight of the primary node.
    - If the routing policy is **0**, the value range is **0** to **1000**.
    - If the routing policy is **1**, the value is **0**.
    - If the routing policy is **2**, the value is **1**.
  --new_node_auto_add_status
    optional    string    body    Whether new nodes are automatically associated with proxy instances. To configure this parameter, contact customer service.
    
    **Range**
    - **ON**: New nodes are automatically associated with proxy instances.
    - **OFF**: New nodes are not automatically associated with proxy instances.
  --new_node_weight
    optional    integer    body    Read weight of a new node.
    - If **route_mode** is **0** and **new_node_auto_add_status** is **ON**, the value of this parameter is between from **0** and **1000**.
    - If **route_mode** is not **0** and **new_node_auto_add_status** is **OFF**, this parameter is unavailable.
    - If **route_mode** is not **0** and **new_node_auto_add_status** is **OFF**, this parameter is unavailable.
  --readonly_nodes.[N].id
    optional    string    body    Read replica ID.
  --readonly_nodes.[N].weight
    optional    integer    body    Read weight of the read replica.
    - If the routing policy is **0**, the value range is **0** to **1000**.
    - If the routing policy is **1** or **2**, the value is **0** or **1**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ModifyGaussMySqlProxyRouteMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ModifyGaussMySqlProxyRouteMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "master_weight": 0,
    "new_node_auto_add_status": "string",
    "new_node_weight": 0,
    "readonly_nodes": [
      {
        "id": "string",
        "weight": 0
      }
    ],
    "route_mode": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ModifyGaussMySqlProxyRouteMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87c11411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateGaussMySqlProxy

This API is used to enable database proxy in ELB mode.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --flavor_ref
    required    string    body    Proxy specification code.
  --node_num
    required    integer    body    Number of proxy instance nodes. It is an integer from 2 to 32.
  --new_node_auto_add_status
    optional    string    body    Whether new nodes are automatically associated with proxy instances. To configure this parameter, contact customer service.
    
    **Range**
    - **ON**: New nodes are automatically associated with proxy instances.
    - **OFF**: New nodes are not automatically associated with proxy instances.
  --new_node_weight
    optional    integer    body    Read weight of a new node.
    - If **route_mode** is **0** and **new_node_auto_add_status** is **ON**, the value ranges from 0 to 1000.
    - If **route_mode** is not **0** and **new_node_auto_add_status** is **OFF**, this parameter is unavailable.
  --nodes_read_weight.[N].id
    optional    string    body    Database node ID.
  --nodes_read_weight.[N].weight
    optional    integer    body    Weight. Value range: 0–1000.
  --proxy_ip
    optional    string    body    Database Proxy IP Addresses.
  --proxy_mode
    optional    string    body    Proxy instance type. The default value is **readwrite**.
  --proxy_name
    optional    string    body    Proxy instance name. Instances of the same type can have same names under the same tenant.
    
    The name must start with a letter and consist of 4 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
  --proxy_nodes_az_list.[N]
    optional    array<string>    body    The availability zone setting for the database proxy node.
  --route_mode
    optional    integer    body    Routing policy of the proxy instance.
    
    Value:
    - **0** (default value): weighted
    - **1**: load balancing (The primary node does not process read requests.)
    - **2**: load balancing (The primary node processes read requests.)
  --subnet_id
    optional    string    body    Subnet ID in the VPC hosting the DB instance.
```

## Examples

1. Run `hcloud GaussDB CreateGaussMySqlProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlProxy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "flavor_ref": "value",
    "new_node_auto_add_status": "value",
    "new_node_weight": 1,
    "node_num": 1,
    "nodes_read_weight": [
      {
        "id": "value",
        "weight": 1
      }
    ],
    "proxy_ip": "value",
    "proxy_mode": "value",
    "proxy_name": "value",
    "proxy_nodes_az_list": [
      {}
    ],
    "route_mode": 1,
    "subnet_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CreateGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

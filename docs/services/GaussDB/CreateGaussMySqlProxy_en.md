# CreateGaussMySqlProxy

This API is used to enable database proxy in ELB mode.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy`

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlProxy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flavor_ref": "string",
    "new_node_auto_add_status": "string",
    "new_node_weight": 0,
    "node_num": 0,
    "nodes_read_weight": [
      {
        "id": "string",
        "weight": 0
      }
    ],
    "proxy_ip": "string",
    "proxy_mode": "readwrite",
    "proxy_name": "string",
    "proxy_nodes_az_list": [
      {}
    ],
    "route_mode": 0,
    "subnet_id": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateGaussMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

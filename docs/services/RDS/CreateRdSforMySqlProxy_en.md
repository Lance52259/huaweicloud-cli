# CreateRdSforMySqlProxy

Creating a Proxy Instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/open`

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
  --flavor_ref
    required    string    body    Proxy specification code.
    
        - When the region supports the database proxy in Ha mode, this parameter is invalid.
        - When the region supports the database proxy in Cluster mode, set this parameter to the value of [code] in [Specification information] in the response of the interface for [Querying Proxy Instance Specifications].
  --node_num
    required    integer    body    Proxy instance nodes num.
    
        - When the region supports the database proxy in Ha mode, Set this parameter to the fixed value 2.
        - When the region supports the database proxy in Cluster mode, Minimum value is 2, Maximum value is the value of [max_proxy_node_num] in the interface for [Querying Proxy Instances].
  --nodes_read_weight.[N].instance_id
    required    string    body    Instance ID.
  --nodes_read_weight.[N].weight
    required    integer    body    Weight assigned to the node.
  --proxy_mode
    optional    string    body    Proxy instance type. The default type is readwrite.
    
        readwrite: read and write.
        readonly: read-only.
  --proxy_name
    optional    string    body    Proxy instance name. Instances of the same type can have same names under the same tenant.
    
    The name consists of 4 to 64 characters and starts with a letter. It is case-sensitive and can contain only letters, digits, hyphens (-), and underscores (_).
    
    If this parameter is not specified or only the Ha database proxy is supported, the system generates a random name.
  --route_mode
    optional    integer    body    Routing policy of the proxy instance.
    Value:
        0: (default value): weighted.
        1: load balancing (The primary node does not process read requests.).
        2: load balancing (The primary node processes read requests.).
    
        - To use the load balancing mode, contact the customer service.
  --subnet_id
    optional    string    body    Subnet ID in the VPC of the database.
    The value can be any subnet ID in the VPC where the instance resides.
    
        - To use the load balancing mode, contact the customer service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateRdSforMySqlProxy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateRdSforMySqlProxy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flavor_ref": "rds.proxy.xlarge.2",
    "node_num": 2,
    "nodes_read_weight": [
      {
        "instance_id": "ba0fd7c13cca4655820e0f858d5d467bin01",
        "weight": 1
      }
    ],
    "proxy_mode": "value",
    "proxy_name": "proxy-test",
    "route_mode": 0,
    "subnet_id": "6991d82d-9166-4aff-a1fa-d2a8748b7084"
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
hcloud RDS CreateRdSforMySqlProxy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "09908118-8e32-4742-982a-7be194f59e1d"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# AddClusterPort

This API is used to create a cluster port.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dew/cpcs/cluster/{{cluster_id}}/port`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --cluster_id
    required    string    body    Cluster ID.
  --elb_id
    required    string    body    ELB ID. The port mapping will be created in the ELB.
  --lb_listener_port
    required    integer    body    Port of the listener created for the proxy channel in ELB.
  --mode
    required    string    body    Mode of the added port. Except VPN, other services support only **PROXY**.
  --server_port
    required    integer    body    Port of the backend server in the backend service group created for the proxy channel in ELB. It does not have a default value.
  --tunnel_lb_listener_port
    optional    integer    body    Port of the listener created for the VPN tunnel in ELB. This parameter is mandatory when **mode** is set to **TUNNEL**.
  --tunnel_server_port
    optional    integer    body    Port of the backend server in the backend service group created for the VPN tunnel in ELB.
    This parameter is mandatory when **mode** is set to **TUNNEL**. The default value is **20706**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS AddClusterPort --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS AddClusterPort --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "elb_id": "string",
    "lb_listener_port": 1,
    "mode": "PROXY",
    "server_port": 17443,
    "tunnel_lb_listener_port": "",
    "tunnel_server_port": 0
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS AddClusterPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    uuid
  cluster_id
    string    ID of the cluster to which the port belongs.
  elb_id
    string    ELB ID of the tenant.
  elb_ip
    string    ELB IP address of the tenant.
  mode
    string    **PROXY**: proxy mode port
    **TUNNEL**: user-defined port in tunnel mode
    **TUNNEL_FIXED**: fixed tunnel port in tunnel mode
  listener_port
    integer    ELB listening port.
  listener_id
    string    ELB listener ID.
  server_group_port
    integer    Service port of the backend server bound to the backend server group.
  server_group_id
    string    Backend server group ID.
  project_id
    string    Project ID.
  validate_time
    string    Last verification time.
  wrong
    boolean    Whether the resource is abnormal.
    This API is used by CPCS to perform operations on the ELB of a tenant. Tenants can perform operations on the port mapping created by CPCS. CPCS provides a detection API to check whether the listening port created by CPCS is correct.
  wrong_msg
    string    If the port is incorrect, that is, **wrong=true**, the value indicates the incorrect description of the field.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": "string",
  "elb_id": "string",
  "elb_ip": "string",
  "id": "string",
  "listener_id": "string",
  "listener_port": 0,
  "mode": "PROXY",
  "project_id": "string",
  "server_group_id": "string",
  "server_group_port": 0,
  "validate_time": "string",
  "wrong": true,
  "wrong_msg": "Incorrect number of backend servers in the backend service group."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

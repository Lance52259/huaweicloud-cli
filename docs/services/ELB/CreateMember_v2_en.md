# CreateMember

This API is used to add a backend server to a specific backend server group.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST /v2/{{project_id}}/elb/pools/{{pool_id}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the ID of the backend server group.
  --member.address
    required    string    body    Specifies the IP address of the backend server. This IP address must be in the subnet specified by **subnet_id**, for example, **192.168.3.11**. The IP address can only be the IP address of the primary network interface.
  --member.protocol_port
    required    integer    body    Specifies the port and protocol used by the backend server.
  --member.subnet_id
    required    string    body    Specifies the ID of the subnet where the backend server works. This subnet must be in the same VPC as the subnet of the load balancer associated with the backend server. Only IPv4 subnets are supported.
  --member.admin_state_up
    optional    boolean    body    Specifies the administrative status of the backend server. This parameter can be used when adding or updating a backend server, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  --member.name
    optional    string    body    Specifies the backend server name.
  --member.tenant_id
    optional    string    body    Specifies the ID of the project where the backend server is used.
  --member.weight
    optional    integer    body    Specifies the weight of the backend server. Requests are routed to backend servers in the backend server group based on their weights. If the weight is set to **0**, the backend server will not accept new requests. This parameter is invalid when **lb_algorithm** of the backend server group to which the backend server belongs is set to **SOURCE_IP**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateMember/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateMember/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "member": {
      "address": "string",
      "admin_state_up": true,
      "name": "string",
      "protocol_port": 0,
      "subnet_id": "string",
      "tenant_id": "string",
      "weight": 0
    }
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateMember/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  member.id
    string    Specifies the backend server ID.
  member.project_id
    string    Specifies the ID of the project where the backend server is used.
  member.tenant_id
    string    Specifies the ID of the project where the backend server is used.
  member.name
    string    Specifies the backend server name.
  member.admin_state_up
    boolean    Specifies the administrative status of the backend server. This parameter can be used when adding or updating a backend server, but its actual value depends on whether the backend server exists. If backend servers exist, the value is **true**. Otherwise, the value is **false**.
  member.protocol_port
    integer    Specifies the port and protocol used by the backend server.
  member.subnet_id
    string    Specifies the ID of the subnet where the backend server works. This subnet must be in the same VPC as the subnet of the load balancer associated with the backend server. Only IPv4 subnets are supported.
  member.address
    string    Specifies the IP address of the backend server. This IP address must be in the subnet specified by **subnet_id**, for example, **192.168.3.11**. The IP address can only be the IP address of the primary network interface.
  member.weight
    integer    Specifies the weight of the backend server. Requests are routed to backend servers in the backend server group based on their weights. If the weight is set to **0**, the backend server will not accept new requests. This parameter is invalid when **lb_algorithm** of the backend server group to which the backend server belongs is set to **SOURCE_IP**.
  member.operating_status
    string    Specifies the health of the backend server. The value can be one of the following:
    
    + **ONLINE**: The health check is successfully conducted and the backend server is running properly.
    + **OFFLINE**: The health check is abnormal and the backend server is running improperly. The load balancer stops distributing traffic to this server until it recovers.
    + **NO_MONITOR**: No health checks are configured, or the value of **admin_state_up** is **false**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "member": {
    "address": "192.168.44.11",
    "admin_state_up": true,
    "id": "c0042496-e220-44f6-914b-e6ca33bab503",
    "name": "member-jy-tt-1",
    "operating_status": "ONLINE",
    "project_id": "145483a5107745e9b3d80f956713e6a3",
    "protocol_port": 88,
    "subnet_id": "33d8b01a-bbe6-41f4-bc45-78a1d284d503",
    "tenant_id": "145483a5107745e9b3d80f956713e6a3",
    "weight": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

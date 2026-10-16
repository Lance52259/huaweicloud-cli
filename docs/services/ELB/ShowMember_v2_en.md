# ShowMember

This API is used to query details about a backend server using its ID.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/pools/{{pool_id}}/members/{{member_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --member_id
    required    string    path    Specifies the backend server ID.
  --pool_id
    required    string    path    Specifies the ID of the backend server group.
```

## Examples

```bash
hcloud ELB ShowMember/v2 --cli-profile=profileName --project_id=value --member_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "member": {
    "address": "192.172.3.100",
    "admin_state_up": true,
    "id": "e58f5bfa-0e46-4bc5-951c-8473d3e5f24a",
    "name": "",
    "operating_status": "ONLINE",
    "project_id": "145483a5107745e9b3d80f956713e6a3",
    "protocol_port": 8080,
    "subnet_id": "823d5866-6e30-45c2-9b1a-a1ebc3757fdb",
    "tenant_id": "145483a5107745e9b3d80f956713e6a3",
    "weight": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

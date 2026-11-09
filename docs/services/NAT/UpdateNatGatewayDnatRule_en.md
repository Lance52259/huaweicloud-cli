# UpdateNatGatewayDnatRule

This API is used to update a specified DNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/dnat_rules/{{dnat_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dnat_rule_id
    required    string    path    Specifies the DNAT rule ID.
  --dnat_rule.nat_gateway_id
    required    string    body    Specifies the NAT gateway ID.
  --dnat_rule.description
    optional    string    body    Provides supplementary information about the DNAT rule. The description can contain a maximum of 255 characters.
  --dnat_rule.external_service_port
    optional    integer    body    Specifies the port number used by the floating IP address to provide services for external systems.
    Supported range: 0 to 65535
  --dnat_rule.external_service_port_range
    optional    string    body    Specifies the port range used by the floating IP address for providing services accessible from the Internet.
    The number of ports must be the same as that of internal _service_port_range.
    Supported range: 1to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  --dnat_rule.floating_ip_id
    optional    string    body    Specifies the EIP ID.
  --dnat_rule.global_eip_id
    optional    string    body    Specifies the ID of a global EIP in the entire domain.
  --dnat_rule.internal_service_port
    optional    integer    body    Specifies the port number used by the ECS or BMS to provide services for external systems.
    Supported range: 0 to 65535
  --dnat_rule.internal_service_port_range
    optional    string    body    Specifies the port range used by the ECS or BMS to provide services for external systems.
    The number of ports must be the same as that of external _service_port_range.
    Supported range: 1 to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  --dnat_rule.port_id
    optional    string    body    Specifies the port ID of the ECS or BMS. This parameter is used in VPC scenarios. Either this parameter or private_ip must be specified.
  --dnat_rule.private_ip
    optional    string    body    Specifies the user's private IP address. This parameter is used in Direct Connect and Cloud Connect scenarios. Either this parameter or port_id must be specified.
  --dnat_rule.protocol
    optional    string    body    Specifies the protocol type. TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY is 6, 17, and 0, respectively.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT UpdateNatGatewayDnatRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT UpdateNatGatewayDnatRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dnat_rule": {
      "description": "dnat rule description",
      "external_service_port": 0,
      "external_service_port_range": "string",
      "floating_ip_id": "string",
      "global_eip_id": "string",
      "internal_service_port": 0,
      "internal_service_port_range": "string",
      "nat_gateway_id": "string",
      "port_id": "string",
      "private_ip": "string",
      "protocol": "tcp"
    }
  },
  "path": {
    "dnat_rule_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT UpdateNatGatewayDnatRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dnat_rule.id
    string    Specifies the DNAT rule ID.
  dnat_rule.tenant_id
    string    Specifies the project ID.
  dnat_rule.description
    string    Provides supplementary information about the DNAT rule. You can enter up to 255 characters.
  dnat_rule.port_id
    string    Specifies the port ID of the ECS or BMS. This parameter is used in VPC scenarios. Either this parameter or private_ip must be specified.
  dnat_rule.private_ip
    string    Specifies the user's private IP address. This parameter is used in Direct Connect and Cloud Connect scenarios. Either this parameter or port_id must be specified.
  dnat_rule.internal_service_port
    integer    Specifies the port number used by the ECS or BMS to provide services for external systems.
    Supported range: 0 to 65535
  dnat_rule.nat_gateway_id
    string    Specifies the ID of the public NAT gateway.
  dnat_rule.floating_ip_id
    string    Specifies the EIP ID.
  dnat_rule.floating_ip_address
    string    Specifies the EIP address.
  dnat_rule.external_service_port
    integer    Specifies the port number used by the floating IP address to provide services for external systems.
    Supported range: 0 to 65535
  dnat_rule.status
    string    Specifies the DNAT rule status. 
    The value can be: 
    - ACTIVE: The DNAT rule is available. 
    - PENDING_CREATE: The DNAT rule is being created. 
    - PENDING_UPDATE: The DNAT rule is being updated. 
    - PENDING_DELETE: The DNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The DNAT rule is unavailable.
  dnat_rule.admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  dnat_rule.internal_service_port_range
    string    Specifies the port range used by the ECS or BMS to provide services for external systems.
    The number of ports must be the same as that of external _service_port_range.
    Supported range: 1 to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  dnat_rule.external_service_port_range
    string    Specifies the port range used by the floating IP address for providing services accessible from the Internet.
    The number of ports must be the same as that of internal _service_port_range.
    Supported range: 1 to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  dnat_rule.protocol
    string    Specifies the protocol type. TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY is 6, 17, and 0, respectively.
  dnat_rule.created_at
    string    Specifies the time when the DNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  dnat_rule.global_eip_id
    string    Specifies the ID of a global EIP in the entire domain.
  dnat_rule.global_eip_address
    string    Specifies the global EIP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dnat_rule": {
    "admin_state_up": true,
    "created_at": "2017-11-15 15:44:42.595173",
    "description": "my dnat rule",
    "external_service_port": 242,
    "floating_ip_address": "5.21.11.226",
    "floating_ip_id": "cf99c679-9f41-4dac-8513-9c9228e713e1",
    "id": "79195d50-0271-41f1-bded-4c089b2502ff",
    "internal_service_port": 993,
    "nat_gateway_id": "a78fb3eb-1654-4710-8742-3fc49d5f04f8",
    "port_id": "9a469561-daac-4c94-88f5-39366e5ea193",
    "protocol": "tcp",
    "status": "ACTIVE",
    "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

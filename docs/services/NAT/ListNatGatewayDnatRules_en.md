# ListNatGatewayDnatRules

This API is used to query DNAT rules.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v2/{{project_id}}/dnat_rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  --created_at
    optional    string    query    Specifies the time when the DNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  --description
    optional    string    query    Provides supplementary information about the DNAT rule. The description can contain a maximum of 255 characters.
  --external_service_port
    optional    integer    query    Specifies the port number used by the floating IP address to provide services for external systems.
    Supported range: 0 to 65535
  --floating_ip_address
    optional    string    query    Specifies the EIP address.
  --floating_ip_id
    optional    string    query    Specifies the EIP ID.
  --global_eip_address
    optional    string    query    Specifies the global EIP.
  --global_eip_id
    optional    string    query    Specifies the global EIP ID.
  --id
    optional    string    query    Specifies the DNAT rule ID.
  --internal_service_port
    optional    integer    query    Specifies the port number used by the Elastic Cloud Server (ECS) or Bare Metal Server (BMS) to provide services for external systems.
    Supported range: 0 to 65535
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    Value range: 0 to 2000
    Default value: 2000
  --marker
    optional    string    query    Specifies the ID of the resource from which a pagination query starts, indicating that the query starts from the next record of the specified resource.
    - If parameters marker and limit are not specified, all resource records (2,000 by default) on the first page will be returned.
    - If marker is not specified and limit is set to 10, the first to tenth resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is set to 10, the 11th to 20th resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is not specified, the eleventh and subsequent resource records (2,000 by default) will be returned.
  --nat_gateway_id
    optional    array<string>    query    Specifies the ID of the public NAT gateway.
  --port_id
    optional    string    query    Specifies the port ID of the ECS or BMS. This parameter is used in VPC scenarios. Either this parameter or private_ip must be specified.
  --private_ip
    optional    string    query    Specifies the user's private IP address. This parameter is used in Direct Connect and Cloud Connect scenarios. Either this parameter or port_id must be specified.
  --protocol
    optional    array<string>    query    Specifies the protocol type. TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY is 6, 17, and 0, respectively.
  --status
    optional    array<string>    query    Specifies the DNAT rule status. 
    The value can be: 
    - ACTIVE: The DNAT rule is available. 
    - PENDING_CREATE: The DNAT rule is being created. 
    - PENDING_UPDATE: The DNAT rule is being updated. 
    - PENDING_DELETE: The DNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The DNAT rule is unavailable.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListNatGatewayDnatRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListNatGatewayDnatRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "created_at": "value",
    "description": "value",
    "external_service_port": 1,
    "floating_ip_address": "value",
    "floating_ip_id": "value",
    "global_eip_address": "value",
    "global_eip_id": "value",
    "id": "value",
    "internal_service_port": 1,
    "limit": 1,
    "marker": "value",
    "nat_gateway_id": [
      "value1"
    ],
    "port_id": "value",
    "private_ip": "value",
    "protocol": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListNatGatewayDnatRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dnat_rules.[N].id
    string    Specifies the DNAT rule ID.
  dnat_rules.[N].tenant_id
    string    Specifies the project ID.
  dnat_rules.[N].description
    string    Provides supplementary information about the DNAT rule. You can enter up to 255 characters.
  dnat_rules.[N].port_id
    string    Specifies the port ID of the ECS or BMS. This parameter is used in VPC scenarios. Either this parameter or private_ip must be specified.
  dnat_rules.[N].private_ip
    string    Specifies the user's private IP address. This parameter is used in Direct Connect and Cloud Connect scenarios. Either this parameter or port_id must be specified.
  dnat_rules.[N].internal_service_port
    integer    Specifies the port number used by the ECS or BMS to provide services for external systems.
    Supported range: 0 to 65535
  dnat_rules.[N].nat_gateway_id
    string    Specifies the ID of the public NAT gateway.
  dnat_rules.[N].floating_ip_id
    string    Specifies the EIP ID.
  dnat_rules.[N].floating_ip_address
    string    Specifies the EIP address.
  dnat_rules.[N].external_service_port
    integer    Specifies the port number used by the floating IP address to provide services for external systems.
    Supported range: 0 to 65535
  dnat_rules.[N].status
    string    Specifies the DNAT rule status. 
    The value can be: 
    - ACTIVE: The DNAT rule is available. 
    - PENDING_CREATE: The DNAT rule is being created. 
    - PENDING_UPDATE: The DNAT rule is being updated. 
    - PENDING_DELETE: The DNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The DNAT rule is unavailable.
  dnat_rules.[N].admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  dnat_rules.[N].internal_service_port_range
    string    Specifies the port range used by the ECS or BMS to provide services for external systems.
    The number of ports must be the same as that of external _service_port_range.
    Supported range: 1 to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  dnat_rules.[N].external_service_port_range
    string    Specifies the port range used by the floating IP address for providing services accessible from the Internet.
    The number of ports must be the same as that of internal _service_port_range.
    Supported range: 1 to 65535
    Specify two port numbers separated by a single hyphen (-) and no blank spaces in the format, x-y, where x is lower than y.
  dnat_rules.[N].protocol
    string    Specifies the protocol type. TCP, UDP, and ANY are supported.
    The protocol number of TCP, UDP, and ANY is 6, 17, and 0, respectively.
  dnat_rules.[N].created_at
    string    Specifies the time when the DNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  dnat_rules.[N].global_eip_id
    string    Specifies the ID of a global EIP in the entire domain.
  dnat_rules.[N].global_eip_address
    string    Specifies the global EIP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dnat_rules": [
    {
      "admin_state_up": true,
      "created_at": "2017-11-15 15:44:42.595173",
      "description": "my dnat rule 01",
      "external_service_port": 242,
      "floating_ip_address": "5.21.11.226",
      "floating_ip_id": "bf99c679-9f41-4dac-8513-9c9228e713e1",
      "id": "79195d50-0271-41f1-bded-4c089b2502ff",
      "internal_service_port": 993,
      "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
      "port_id": "9a469561-daac-4c94-88f5-39366e5ea193",
      "private_ip": "",
      "protocol": "tcp",
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526d"
    },
    {
      "admin_state_up": true,
      "created_at": "2017-11-16 15:44:42.595173",
      "description": "my dnat rule 01",
      "external_service_port": 0,
      "floating_ip_address": "5.21.11.227",
      "floating_ip_id": "cf99c679-9f41-4dac-8513-9c9228e713e1",
      "id": "89195d50-0271-41f1-bded-4c089b2502ff",
      "internal_service_port": 0,
      "nat_gateway_id": "dda3a125-2406-456c-a11f-598e10578541",
      "port_id": "",
      "private_ip": "192.168.1.100",
      "protocol": "any",
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526d"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

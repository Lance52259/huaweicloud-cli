# CreateNatGatewaySnatRule

This API is used to create an SNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v2/{{project_id}}/snat_rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snat_rule.floating_ip_id
    required    string    body    Specifies the EIP ID. Use commas (,) to separate multiple EIP IDs.
    The maximum length is 4096 bytes.
    The number of EIP IDs cannot exceed 20.
  --snat_rule.nat_gateway_id
    required    string    body    Specifies the ID of the public NAT gateway.
  --snat_rule.cidr
    optional    string    body    Specifies a CIDR block or a host IP address. Configure either cidr or network_id.
    If Source_type is set to 0, cidr must be a subset of the VPC subnet CIDR block.
    If Source_type is set to 1, cidr must be a CIDR block of your on-premises networks connected to the VPC through Direct Connect or Cloud Connect.
  --snat_rule.description
    optional    string    body    Provides supplementary information about the SNAT rule. The description can contain a maximum of 255 characters.
  --snat_rule.global_eip_id
    optional    string    body    Specifies the ID of a global EIP in the entire domain.
  --snat_rule.network_id
    optional    string    body    Specifies the network ID used by the SNAT rule. Configure either network_id or cidr.
  --snat_rule.source_type
    optional    integer    body    Specifies the resource type.
    The value can be:
    - 0: VPC. Either network_id or cidr can be specified.
    - 1: Direct Connect/Cloud Connect. Only cidr can be specified.
    If no value is entered, the default value 0 (VPC) is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT CreateNatGatewaySnatRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT CreateNatGatewaySnatRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "snat_rule": {
      "cidr": "string",
      "description": "snat rule description",
      "floating_ip_id": "string",
      "global_eip_id": "string",
      "nat_gateway_id": "0adefb29-a6c2-48a5-8637-2be67fa03fec",
      "network_id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "source_type": 0
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT CreateNatGatewaySnatRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  snat_rule.id
    string    Specifies the SNAT rule ID.
  snat_rule.tenant_id
    string    Specifies the project ID.
  snat_rule.nat_gateway_id
    string    Specifies the ID of the public NAT gateway.
  snat_rule.cidr
    string    Specifies a CIDR block or a host IP address. Configure either cidr or network_id.
    If Source_type is set to 0, cidr must be a subset of the VPC subnet CIDR block.
    If Source_type is set to 1, cidr must be a CIDR block of your on-premises networks connected to the VPC through Direct Connect or Cloud Connect.
  snat_rule.source_type
    integer    Specifies the resource type.
    The value can be:
    - 0: VPC. Either network_id or cidr can be specified.
    - 1: Direct Connect/Cloud Connect. Only cidr can be specified.
    If no value is entered, the default value 0 (VPC) is used.
  snat_rule.floating_ip_id
    string    Specifies the EIP ID. Use commas (,) to separate multiple EIP IDs.
    The maximum length is 4096 bytes.
  snat_rule.description
    string    Provides supplementary information about the SNAT rule. The description can contain a maximum of 255 characters.
  snat_rule.status
    string    Specifies the SNAT rule status. 
    The value can be: 
    - ACTIVE: The SNAT rule is available. 
    - PENDING_CREATE: The SNAT rule is being created. 
    - PENDING_UPDATE: The SNAT rule is being updated. 
    - PENDING_DELETE: The SNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The SNAT rule is unavailable.
  snat_rule.created_at
    string    Specifies the time when the SNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  snat_rule.network_id
    string    Specifies the network ID used by the SNAT rule. Configure either network_id or cidr.
  snat_rule.admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  snat_rule.floating_ip_address
    string    Specifies the EIP. Use commas (,) to separate multiple EIPs.
    The maximum length is 1024 bytes.
  snat_rule.global_eip_id
    string    Specifies the ID of a global EIP in the entire domain.
  snat_rule.global_eip_address
    string    Specifies the global EIP address.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "snat_rule": {
    "admin_state_up": true,
    "cidr": "172.30.0.0/24",
    "created_at": "2017-11-18 07:54:21.665430",
    "description": "",
    "floating_ip_address": "5.21.11.226",
    "floating_ip_id": "bdc10a4c-d81a-41ec-adf7-de857f7c812a",
    "id": "5b95c675-69c2-4656-ba06-58ff72e1d338",
    "nat_gateway_id": "a78fb3eb-1654-4710-8742-3fc49d5f04f8",
    "source_type": 1,
    "status": "PENDING_CREATE",
    "tenant_id": "27e25061336f4af590faeabeb7fcd9a3"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

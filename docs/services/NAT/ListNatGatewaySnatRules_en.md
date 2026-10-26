# ListNatGatewaySnatRules

This API is used to query SNAT rules.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v2/{{project_id}}/snat_rules`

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
  --cidr
    optional    string    query    Specifies a CIDR block or a host IP address. Configure either cidr or network_id.
    If Source_type is set to 0, cidr must be a subset of the VPC subnet CIDR block.
    If Source_type is set to 1, cidr must be a CIDR block of your on-premises networks connected to the VPC through Direct Connect or Cloud Connect.
  --created_at
    optional    string    query    Specifies the time when the SNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  --description
    optional    string    query    Provides supplementary information about the SNAT rule. The description can contain a maximum of 255 characters.
  --floating_ip_address
    optional    string    query    Specifies the EIP. Use commas (,) to separate multiple EIPs.
    The maximum length is 1,024 bytes.
  --floating_ip_id
    optional    string    query    Specifies the EIP ID. Use commas (,) to separate multiple EIP IDs.
    The maximum length is 4,096 bytes.
  --global_eip_address
    optional    string    query    Specifies the global EIP. Use commas (,) to separate multiple global EIPs.
    The maximum length is 1,024 bytes.
  --global_eip_id
    optional    string    query    Specifies the global EIP ID. Use commas (,) to separate multiple global EIP IDs.
    The maximum length is 4,096 bytes.
  --id
    optional    string    query    Specifies the SNAT rule ID.
  --limit
    optional    integer    query    Specifies the number of records displayed on each page.
    Value range: 1 to 2000
    Default value: 2000
  --marker
    optional    string    query    Specifies the ID of the resource from which a pagination query starts, indicating that the query starts from the next record of the specified resource.
    - If parameters marker and limit are not specified, all resource records (2,000 by default) on the first page will be returned.
    - If marker is not specified and limit is set to 10, the first to tenth resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is set to 10, the 11th to 20th resource records will be returned.
    - If marker is set to the resource ID of the tenth record and limit is not specified, the eleventh and subsequent resource records (2,000 by default) will be returned.
  --nat_gateway_id
    optional    array<string>    query    Specifies the ID of the public NAT gateway.
  --network_id
    optional    string    query    Specifies the network ID used by the SNAT rule. Configure either network_id or cidr.
  --source_type
    optional    integer    query    Specifies the resource type.
    The value can be:
    - 0: VPC. Either network_id or cidr can be specified.
    - 1: Direct Connect/Cloud Connect. Only cidr can be specified.
    If no value is entered, the default value 0 (VPC) is used.
  --status
    optional    string    query    Specifies the SNAT rule status. 
    The value can be: 
    - ACTIVE: The SNAT rule is available. 
    - PENDING_CREATE: The SNAT rule is being created. 
    - PENDING_UPDATE: The SNAT rule is being updated. 
    - PENDING_DELETE: The SNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The SNAT rule is unavailable.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud NAT ListNatGatewaySnatRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListNatGatewaySnatRules --skeleton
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
    "cidr": "value",
    "created_at": "value",
    "description": "value",
    "floating_ip_address": "value",
    "floating_ip_id": "value",
    "global_eip_address": "value",
    "global_eip_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "nat_gateway_id": [
      "value1"
    ],
    "network_id": "value",
    "source_type": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud NAT ListNatGatewaySnatRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  snat_rules.[N].id
    string    Specifies the SNAT rule ID.
  snat_rules.[N].tenant_id
    string    Specifies the project ID.
  snat_rules.[N].nat_gateway_id
    string    Specifies the ID of the public NAT gateway.
  snat_rules.[N].cidr
    string    Specifies a CIDR block or a host IP address. Configure either cidr or network_id.
    If Source_type is set to 0, cidr must be a subset of the VPC subnet CIDR block.
    If Source_type is set to 1, cidr must be a CIDR block of your on-premises networks connected to the VPC through Direct Connect or Cloud Connect.
  snat_rules.[N].source_type
    integer    Specifies the resource type.
    The value can be:
    - 0: VPC. Either network_id or cidr can be specified.
    - 1: Direct Connect/Cloud Connect. Only cidr can be specified.
    If no value is entered, the default value 0 (VPC) is used.
  snat_rules.[N].floating_ip_id
    string    Specifies the EIP ID. Use commas (,) to separate multiple EIP IDs.
    The maximum length is 4096 bytes.
  snat_rules.[N].description
    string    Provides supplementary information about the SNAT rule. The description can contain a maximum of 255 characters.
  snat_rules.[N].status
    string    Specifies the SNAT rule status. 
    The value can be: 
    - ACTIVE: The SNAT rule is available. 
    - PENDING_CREATE: The SNAT rule is being created. 
    - PENDING_UPDATE: The SNAT rule is being updated. 
    - PENDING_DELETE: The SNAT rule is being deleted. 
    - EIP_FREEZED: The EIP is frozen. 
    - INACTIVE: The SNAT rule is unavailable.
  snat_rules.[N].created_at
    string    Specifies the time when the SNAT rule is created, format yyyy-mm-dd hh:mm:ss.SSSSSS.
  snat_rules.[N].network_id
    string    Specifies the network ID used by the SNAT rule. Configure either network_id or cidr.
  snat_rules.[N].admin_state_up
    boolean    Specifies whether the instance is unfrozen or frozen.
    The value can be:
    - true: unfrozen.
    - false: frozen.
  snat_rules.[N].floating_ip_address
    string    Specifies the EIP. Use commas (,) to separate multiple EIPs.
  snat_rules.[N].freezed_ip_address
    string    Specifies the frozen EIP. Use commas (,) to separate multiple frozen EIPs.
    The maximum length is 1024 bytes.
  snat_rules.[N].global_eip_id
    string    Specifies the ID of a global EIP in the entire domain.
  snat_rules.[N].global_eip_address
    string    Specifies the global EIP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "snat_rules": [
    {
      "admin_state_up": true,
      "created_at": "2017-11-15 15:44:42.595173",
      "description": "my snat rule 01",
      "floating_ip_address": "5.21.11.242",
      "floating_ip_id": "bf99c679-9f41-4dac-8513-9c9228e713e1",
      "freezed_ip_address": "",
      "id": "79195d50-0271-41f1-bded-4c089b2502ff",
      "nat_gateway_id": "cda3a125-2406-456c-a11f-598e10578541",
      "network_id": "9a469561-daac-4c94-88f5-39366e5ea193",
      "source_type": 0,
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    },
    {
      "admin_state_up": true,
      "created_at": "2017-11-17 07:43:44.830845",
      "description": "my snat rule 01",
      "floating_ip_address": "5.21.11.142,5.21.11.143",
      "floating_ip_id": "6e496fba-abe9-4f5e-9406-2ad8c809ac8c",
      "freezed_ip_address": "5.21.11.142",
      "id": "4a1a10d7-0d9f-4846-8cda-24cffeffef5c",
      "nat_gateway_id": "e824f1b4-4290-4ebc-8322-cfff370dbd1e",
      "network_id": "97e89905-f9c8-4ae3-9856-392b0b2fbe7f",
      "source_type": 0,
      "status": "ACTIVE",
      "tenant_id": "d199ba7e0ba64899b2e81518104b1526"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

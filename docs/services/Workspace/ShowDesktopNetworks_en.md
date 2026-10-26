# ShowDesktopNetworks

Queries desktop VPCs, subnets, private IP addresses, EIPs, and security groups.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/networks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_ids
    optional    array<string>    query    Desktop IDs. The value ranges from 1 to 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ShowDesktopNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ShowDesktopNetworks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_ids": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ShowDesktopNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  networks.[N].computer_name
    string    Desktop name.
  networks.[N].computer_id
    string    Desktop ID.
  networks.[N].computer_ip
    string    Desktop IP address.
  networks.[N].network_infos.[N].vpc_info.id
    string    ID of the VPC where the desktop is located.
  networks.[N].network_infos.[N].vpc_info.name
    string    Name of the VPC where the desktop is located.
  networks.[N].network_infos.[N].vpc_info.cidr
    string    VPC CIDR block where the desktop is located.
  networks.[N].network_infos.[N].subnet_info.id
    string    ID of the subnet where the desktop is located.
  networks.[N].network_infos.[N].subnet_info.name
    string    Name of the subnet where the desktop is located.
  networks.[N].network_infos.[N].subnet_info.cidr
    string    Subnet CIDR block where the desktop is located.
  networks.[N].network_infos.[N].port_info.id
    string    Unique ID of the private IP address.
  networks.[N].network_infos.[N].port_info.ip_address
    string    Private IP address.
  networks.[N].network_infos.[N].public_ip_info.id
    string    Unique ID of the EIP.
  networks.[N].network_infos.[N].public_ip_info.public_ip_address
    string    EIP.
  networks.[N].network_infos.[N].security_groups.[N].id
    string    Security group ID.
  networks.[N].network_infos.[N].security_groups.[N].name
    string    Security group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "computer_id": "string",
      "computer_ip": "string",
      "computer_name": "string",
      "network_infos": [
        {
          "port_info": {
            "id": "string",
            "ip_address": "string"
          },
          "public_ip_info": {
            "id": "string",
            "public_ip_address": "string"
          },
          "security_groups": [
            {
              "id": "string",
              "name": "string"
            }
          ],
          "subnet_info": {
            "cidr": "string",
            "id": "string",
            "name": "string"
          },
          "vpc_info": {
            "cidr": "string",
            "id": "string",
            "name": "string"
          }
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreatePrivateip

This API is used to assign a private IP address. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v1/{{project_id}}/privateips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --privateips.[N].subnet_id
    required    string    body    ID of the subnet from which IP addresses are assigned.
  --privateips.[N].ip_address
    optional    string    body    Specify an IP address to be assigned.
    Available and unassigned IP addresses in the subnet segment. If the IP address is not specified, the system automatically assigns an IP address.
```

## Examples

```bash
hcloud VPC CreatePrivateip/v2 --cli-profile=profileName --project_id=value --privateips.[N].subnet_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  privateips.[N].status
    string    Status of the private IP address.
     - ACTIVE
     - DOWN
  privateips.[N].id
    string    Private IP address ID
  privateips.[N].subnet_id
    string    ID of the subnet from which IP addresses are assigned.
  privateips.[N].tenant_id
    string    Project ID
  privateips.[N].device_owner
    string    Resource using the private IP address. The parameter is left blank if it is not used.
    The value can be network:dhcp, network:router_interface_distributed, or compute:xxx. (In compute:xxx, xxx specifies the AZ name, for example, compute:aa-bb-cc indicates that the private IP address is used by an ECS in the aa-bb-cc AZ).
    The value range specifies only the type of private IP addresses supported by the current service.
  privateips.[N].ip_address
    string    Assigned private IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "privateips": [
    {
      "device_owner": "",
      "id": "c60c2ce1-1e73-44bd-bf48-fd688448ff7b",
      "ip_address": "192.168.1.10",
      "status": "DOWN",
      "subnet_id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "device_owner": "",
      "id": "4b123c18-ae92-4dfa-92cd-d44002359aa1",
      "ip_address": "192.168.1.17",
      "status": "DOWN",
      "subnet_id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

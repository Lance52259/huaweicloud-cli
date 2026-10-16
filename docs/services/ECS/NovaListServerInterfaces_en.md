# NovaListServerInterfaces

This API is used to query information about ECS NICs.
To view application examples about ECS NIC applications, see [Attaching a NIC to an ECS](https://support.huaweicloud.com/intl/en-us/api-ecs/ecs_04_0005.html).

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/os-interface`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaListServerInterfaces --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    Specifies the NIC IP address.
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    Specifies the ID of the subnet used by the NIC.
  interfaceAttachments.[N].mac_addr
    string    Specifies the MAC address.
  interfaceAttachments.[N].net_id
    string    Specifies the network ID.
  interfaceAttachments.[N].port_id
    string    Specifies the port ID.
  interfaceAttachments.[N].port_state
    string    Specifies the port state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interfaceAttachments": [
    {
      "fixed_ips": [
        {
          "ip_address": "192.168.1.3",
          "subnet_id": "f8a6e8f8-c2ec-497c-9f23-da9616de54ef"
        }
      ],
      "mac_addr": "fa:16:3e:4c:2c:30",
      "net_id": "3cb9bc59-5699-4588-a4b1-b87f96708bc6",
      "port_id": "ce531f90-199f-48c0-816c-13e38010b442",
      "port_state": "ACTIVE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

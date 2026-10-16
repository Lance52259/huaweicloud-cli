# NovaAttachInterface

This API is used to add a NIC to an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/servers/{{server_id}}/os-interface`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --interfaceAttachment.fixed_ips.[N].ip_address
    optional    string    body    Specifies the IP address.
  --interfaceAttachment.net_id
    optional    string    body    Specifies the network ID. Either port_id or net_id is used each time.
  --interfaceAttachment.port_id
    optional    string    body    Specifies the port ID. Either port_id or net_id is used each time.
```

## Examples

1. Run `hcloud ECS NovaAttachInterface --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaAttachInterface --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "interfaceAttachment": {
      "fixed_ips": [
        {
          "ip_address": "value"
        }
      ],
      "net_id": "value",
      "port_id": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaAttachInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  interfaceAttachment.fixed_ips.[N].ip_address
    string    Specifies the NIC IP address.
  interfaceAttachment.fixed_ips.[N].subnet_id
    string    Specifies the ID of the subnet used by the NIC.
  interfaceAttachment.mac_addr
    string    Specifies the MAC address.
  interfaceAttachment.net_id
    string    Specifies the network ID.
  interfaceAttachment.port_id
    string    Specifies the port ID.
  interfaceAttachment.port_state
    string    Specifies the port state.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interfaceAttachment": {
    "fixed_ips": [
      {
        "ip_address": "10.0.1.11",
        "subnet_id": "d9cfef77-0151-4c2a-9ed5-d951ada8adf3"
      }
    ],
    "mac_addr": "fa:16:3e:63:75:b2",
    "net_id": "0dc714fa-9022-4a03-bb22-9821a396bb9d",
    "port_id": " ce531f90-199f-48c0-816c-13e38010b442",
    "port_state": "DOWN"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

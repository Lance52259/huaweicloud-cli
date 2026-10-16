# ShowBaremetalServerInterfaceAttachments

This API is used to query information about NICs attached to a BMS, such as the IP address and MAC address of each NIC.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/baremetalservers/{{server_id}}/os-interface`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID.
```

## Examples

```bash
hcloud BMS ShowBaremetalServerInterfaceAttachments --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  interfaceAttachments.[N].port_state
    string    Specifies the NIC port status. The value can be ACTIVE, BUILD, or DOWN.
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    Specifies the ID of the subnet (subnet_id) corresponding to the private IP address of the NIC.
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    Specifies the NIC private IP address.
  interfaceAttachments.[N].net_id
    string    Specifies the ID of the subnet (network_id) to which the NIC ports belong.
  interfaceAttachments.[N].port_id
    string    Specifies the ID of the NIC port.
  interfaceAttachments.[N].mac_addr
    string    Specifies the MAC address of the NIC.
  interfaceAttachments.[N].driver_mode
    string    Specifies the NIC driver type in Guest OS.
  interfaceAttachments.[N].pci_address
    string    Specifies the BDF number of the NIC in Linux Guest OS.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "interfaceAttachments": [
    {
      "fixed_ips": [
        {
          "ip_address": "192.168.1.147",
          "subnet_id": "a5052101-11e1-4f3d-a5fa-f6ba6791219c"
        }
      ],
      "mac_addr": "fa:16:3e:3b:58:fc",
      "net_id": "ad0fadbf-4bc1-472c-a030-5310e53b3818",
      "port_id": "bb585b04-f2a2-4528-9064-fd0aeb4e15a9",
      "port_state": "ACTIVE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

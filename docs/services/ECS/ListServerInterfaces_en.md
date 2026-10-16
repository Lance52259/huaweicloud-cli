# ListServerInterfaces

This API is used to query NICs of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface`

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
hcloud ECS ListServerInterfaces --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attachableQuantity.free_nic
    integer    Specifies the remaining number of NICs that can be attached to an ECS.
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    Specifies the subnet of the NIC private IP address.
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    Specifies the NIC private IP address.
  interfaceAttachments.[N].mac_addr
    string    Specifies the MAC address of the NIC.
  interfaceAttachments.[N].net_id
    string    Specifies the network ID to which the NIC port belongs.
  interfaceAttachments.[N].port_id
    string    Specifies the NIC port ID.
  interfaceAttachments.[N].port_state
    string    Specifies the NIC port status.
  interfaceAttachments.[N].delete_on_termination
    boolean    Specifies whether to delete a NIC when detaching it.
    true: The NIC will be deleted.
    false: The NIC will not be deleted."
  interfaceAttachments.[N].driver_mode
    string    Specifies the NIC driver type in Guest OS. The value can be virtio or hinic. The default value is virtio.
  interfaceAttachments.[N].min_rate
    integer    Specifies the minimum NIC bandwidth.
  interfaceAttachments.[N].multiqueue_num
    integer    Specifies the number of queues.
    
    The value can be 1, 2, 4, 8, 16, or 28.
  interfaceAttachments.[N].pci_address
    string    Specifies the BDF number of the network interface in Linux GuestOS.
    
    NOTE:
    If the NIC is not supported, no information will be returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachableQuantity": {
    "free_nic": 11
  },
  "interfaceAttachments": [
    {
      "delete_on_termination": false,
      "driver_mode": null,
      "fixed_ips": [
        {
          "ip_address": "192.168.0.33",
          "subnet_id": "ba31e1f5-fa76-4530-862c-5176fad033cf"
        }
      ],
      "mac_addr": "fa:16:3e:45:65:c4",
      "min_rate": null,
      "multiqueue_num": null,
      "net_id": "610a4af2-1d90-4d2b-8057-dc238b26febf",
      "port_id": "04819c0a-6a07-44b6-945e-fb932071888e",
      "port_state": "ACTIVE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

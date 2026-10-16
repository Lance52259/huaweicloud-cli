# ShowServerAttachableNicNum

Querying NICs That Can Be Attached to a VM

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/cloudservers/{{server_id}}/os-interface_extension`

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
hcloud ECS ShowServerAttachableNicNum --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  attachableQuantity.free_efi_nic
    integer    -
  attachableQuantity.free_scsi
    integer    -
  attachableQuantity.free_blk
    integer    -
  attachableQuantity.free_disk
    integer    -
  attachableQuantity.free_nic
    integer    -
  interfaceAttachments.[N].preserve_on_delete
    boolean    -
  interfaceAttachments.[N].port_state
    string    -
  interfaceAttachments.[N].fixed_ips.[N].subnet_id
    string    -
  interfaceAttachments.[N].fixed_ips.[N].ip_address
    string    -
  interfaceAttachments.[N].net_id
    string    -
  interfaceAttachments.[N].port_id
    string    -
  interfaceAttachments.[N].mac_addr
    string    -
  interfaceAttachments.[N].delete_on_termination
    boolean    -
  interfaceAttachments.[N].driver_mode
    string    -
  interfaceAttachments.[N].min_rate
    integer    -
  interfaceAttachments.[N].multiqueue_num
    integer    -
  interfaceAttachments.[N].pci_address
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attachableQuantity": {
    "free_blk": 0,
    "free_disk": 0,
    "free_efi_nic": 0,
    "free_nic": 0,
    "free_scsi": 0
  },
  "interfaceAttachments": [
    {
      "delete_on_termination": true,
      "driver_mode": "string",
      "fixed_ips": [
        {
          "ip_address": "string",
          "subnet_id": "string"
        }
      ],
      "mac_addr": "string",
      "min_rate": 0,
      "multiqueue_num": 0,
      "net_id": "string",
      "pci_address": "string",
      "port_id": "string",
      "port_state": "string",
      "preserve_on_delete": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DeleteSubNetworkInterfaceTag

This API is used to delete a tag from a supplementary network interface.
This API is idempotent. If the key to be deleted does not exist, error 404 is reported. The key cannot be empty or an empty string.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/sub-network-interfaces/{{sub_network_interface_id}}/tags/{{tag_key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --sub_network_interface_id
    required    string    path    **Definition**
    ID of a supplementary network interface.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tag_key
    required    string    path    **Definition**
    Tag key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud VPC DeleteSubNetworkInterfaceTag/v3 --cli-profile=profileName --project_id=value --sub_network_interface_id=value --tag_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

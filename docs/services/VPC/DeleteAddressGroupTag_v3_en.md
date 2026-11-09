# DeleteAddressGroupTag

This API is used to delete a tag from an IP address group.
This API is idempotent. If the key to be deleted does not exist, error 404 is reported. The key cannot be empty or an empty string.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/address-groups/{{address_group_id}}/tags/{{tag_key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address_group_id
    required    string    path    **Definition**
    IP address group ID.
    **Constraints**
    The IP address group with the given ID must exist.
    **Range**
    The value must be a valid UUID.
    **Default Value**
    N/A
  --tag_key
    required    string    path    **Definition**: Tag key.
```

## Examples

```bash
hcloud VPC DeleteAddressGroupTag/v3 --cli-profile=profileName --project_id=value --address_group_id=value --tag_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

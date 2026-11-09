# CreateAddressGroupTag

This API is used to add a tag to an IP address group. Tags help you identify, categorize, and search for cloud resources easier.
This API is idempotent. If a to-be-created tag has the same key as an existing tag, the tag will be created and overwrite the existing one.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/address-groups/{{address_group_id}}/tags`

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
  --tag.[N].key
    required    string    body    Tag key.
    The key of the same resource must be unique.
  --tag.[N].value
    required    string    body    Tag value
```

## Examples

```bash
hcloud VPC CreateAddressGroupTag/v3 --cli-profile=profileName --project_id=value --address_group_id=value --tag.[N].key=value --tag.[N].value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

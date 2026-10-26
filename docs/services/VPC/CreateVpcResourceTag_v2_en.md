# CreateVpcResourceTag

This API is used to create a tag for a VPC.
The API is idempotent. If a to-be-created tag has the same key as an existing tag, the tag will be created and overwrite the existing one.

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/vpcs/{{vpc_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_id
    required    string    path    Unique identifier of the VPC.
    Valid UUID
    The VPC corresponding to the ID must exist.
  --tag.key
    required    string    body    Tag key.
    The key must be unique for each resource.
  --tag.value
    required    string    body    Tag value
```

## Examples

```bash
hcloud VPC CreateVpcResourceTag/v2 --cli-profile=profileName --project_id=value --vpc_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

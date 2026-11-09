# AddClouddcnSubnetsTags

This API is used to add a tag to a CloudDCN subnet.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/clouddcn-subnets/{{resource_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the CloudDCN subnet ID.
  --tag.key
    required    string    body    Specifies the tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tag.value
    required    string    body    Specifies the tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Examples

```bash
hcloud VPC AddClouddcnSubnetsTags/v3 --cli-profile=profileName --project_id=value --resource_id=value --tag.key=value --tag.value=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

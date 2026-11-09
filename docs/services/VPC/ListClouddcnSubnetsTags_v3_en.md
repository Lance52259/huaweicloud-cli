# ListClouddcnSubnetsTags

This API is used to query the tags added to the CloudDCN subnets in a specified project.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/clouddcn-subnets/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud VPC ListClouddcnSubnetsTags/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  total_count
    integer    Specifies the number of CloudDCN subnets in the list.
  tags.[N].key
    string    Specifies the tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  tags.[N].values.[N]
    array<string>    Specifies the tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "tags": [
    {
      "key": "key",
      "values": [
        "value"
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

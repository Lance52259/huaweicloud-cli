# ListAddressGroupTags

This API is used to query all tags of IP address groups in a project.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/address-groups/tags`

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
hcloud VPC ListAddressGroupTags/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key
    The key cannot be left blank.
    Maximum length: 128
  tags.[N].values.[N]
    array<string>    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  request_id
    string    Request ID
  total_count
    integer    Resource quantity
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "a0252d78-4c11-4e72-9705-0661e3545ba7",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

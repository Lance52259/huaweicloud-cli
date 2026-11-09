# ShowAddressGroupTags

This API is used to query tags of a specific IP address group.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/address-groups/{{address_group_id}}/tags`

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
```

## Examples

```bash
hcloud VPC ShowAddressGroupTags/v3 --cli-profile=profileName --project_id=value --address_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  tags.[N].value
    string    Tag value
  request_id
    string    Request ID
  sys_tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  sys_tags.[N].value
    string    Tag value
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

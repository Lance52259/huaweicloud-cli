# ListCloudConnectionTags

This API is used to query the tags added to a cloud connection.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connections/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
```

## Examples

```bash
hcloud CC ListCloudConnectionTags/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  tags.[N].key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  tags.[N].values.[N]
    array<string>    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "2f68486e542a0bb23ab86a826f909ecf",
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1"
      ]
    },
    {
      "key": "key2",
      "values": [
        "value2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

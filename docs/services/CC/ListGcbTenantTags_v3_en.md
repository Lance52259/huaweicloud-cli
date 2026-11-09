# ListGcbTenantTags

This API is used to query all global connection bandwidth tags in an account.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/gcb/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CC ListGcbTenantTags/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
  tags.[N].values.[N]
    array<string>    List of tag values.
  total_count
    integer    Total records.
  request_id
    string    Request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "e3371202-7e85-4c16-bb4b-4e3c092734f7",
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "value2"
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

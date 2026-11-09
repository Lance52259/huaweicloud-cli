# ListResourceTags

This API is used to query tags attached to the specified resource.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/{{resource_type}}/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type
    required    string    path    Resource type. It can be organizations:policies, organizations:ous, organizations:accounts, or organizations:roots.
```

## Examples

```bash
hcloud Organizations ListResourceTags --cli-profile=profileName --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Key. Each tag key can contain a maximum of 127 Unicode characters and cannot be left blank.
  tags.[N].values.[N]
    array<string>    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1",
        "velua2"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

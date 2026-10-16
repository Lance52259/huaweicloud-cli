# ListGcnResourceTags

This API is used to query the tags added to a central network.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/gcn/{{central_network_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
```

## Examples

```bash
hcloud CC ListGcnResourceTags/v3 --cli-profile=profileName --central_network_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sys_tags
    array    All tags.
  sys_tags.key
    string    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  sys_tags.value
    string    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  tags
    array    All tags.
  tags.key
    string    -
  tags.value
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "sys_tags": [
    {
      "key": "key",
      "value": "value"
    }
  ],
  "tags": [
    {
      "key": "key",
      "value": "value"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

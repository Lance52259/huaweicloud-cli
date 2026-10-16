# ShowResourceTag

Querying Resource Tags

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v2.0/resources/{{resource_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    query    Specifies the resource type.
  --project_id
    optional    string    query    Specifies the project ID. This parameter is mandatory for region-specific resources.
```

## Examples

```bash
hcloud TMS ShowResourceTag --cli-profile=profileName --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key. The value can contain up to 36 characters including letters, numbers, hyphens (-), and underscores (_).
  tags.[N].value
    string    Specifies the tag value. The value can contain up to 43 characters including letters, numbers, periods (.), hyphens (-), and underscores (_). It can be an empty string.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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

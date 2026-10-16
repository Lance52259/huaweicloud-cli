# UpdatePredefineTags

This API is used to modifying a predefined tag. 

- Service: TMS (TMS)
- API Version: v1
- Request: `PUT /v1.0/predefine_tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --new_tag.key
    required    string    body    Specifies the tag key. A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --new_tag.value
    required    string    body    Specifies the tag value. A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
  --old_tag.key
    required    string    body    Specifies the tag key. A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --old_tag.value
    required    string    body    Specifies the tag value. A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
```

## Examples

1. Run `hcloud TMS UpdatePredefineTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS UpdatePredefineTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "new_tag": {
      "key": "value",
      "value": "value"
    },
    "old_tag": {
      "key": "value",
      "value": "value"
    }
  }
}
```

```bash
hcloud TMS UpdatePredefineTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

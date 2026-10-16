# ListResourcesTags

Query resource associated tags.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/resources-tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --resIds
    required    string    query    Indicates the resource ids.
```

## Examples

```bash
hcloud ManageOneOCHCS ListResourcesTags --cli-profile=profileName --resIds=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datas": [
    {
      "resId": "123",
      "tags": [
        {
          "id": "id",
          "key": "key1",
          "value": "value1"
        }
      ]
    }
  ],
  "errorMsg": null,
  "retCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.

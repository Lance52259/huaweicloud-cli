# ListAllTags

Query O&M plane full tag list.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/tags-all`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud ManageOneOCHCS ListAllTags --cli-profile=profileName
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
      "isDefault": false,
      "key": "key1",
      "values": [
        {
          "id": "id1",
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

# ListTagTypes

Query O&M plane full tag types.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/tagtypes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --isDefault
    optional    string    query    Indicates whether the tag type is preset. The value can be true or false.
  --name
    optional    string    query    Indicates the tag key.
  --resourceType
    optional    string    query    Indicates the tag's resourceType.
```

## Examples

```bash
hcloud ManageOneOCHCS ListTagTypes --cli-profile=profileName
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
      "columns": {
        "value1": "owner",
        "value2": "Phone No.",
        "value3": "email"
      },
      "id": "123",
      "isDefault": false,
      "key": "key1"
    }
  ],
  "errorMsg": null,
  "retCode": "00000000"
}
```

## Common Error Codes

No built-in error code data for this service.

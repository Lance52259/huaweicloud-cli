# ListResourcesTags

Query resource associated tags.


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/cmdbtag/v1/resources-tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resIds
    required    string    query    Indicates the resource ids.
```

## Examples

```bash
hcloud ManageOneOCHCS ListResourcesTags --cli-profile=profileName --resIds=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

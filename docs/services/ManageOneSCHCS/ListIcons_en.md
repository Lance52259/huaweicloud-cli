# ListIcons

Query the icon list, such as the icon name and icon ID.
1. Obtain the icon list including the icons created in the current VDC and the default icons.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/icons`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
```

## Examples

```bash
hcloud ManageOneSCHCS ListIcons --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "icons": [
    {
      "create_vdc_id": "2324df54gg34",
      "file_name": "ddddd",
      "id": "ahe03d20d3323",
      "type": "user"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

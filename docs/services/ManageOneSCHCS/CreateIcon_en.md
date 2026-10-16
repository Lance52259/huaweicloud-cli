# CreateIcon

Create icons on the pages for defining or modifying products.
1. Create an icon. This API can be combined with the service modification API to modify a service icon.
API request example:
Request body for creating an icon:
{
 "file_name": "testiconname",
 "image_content": "Conversion from an image to a Base64 character string"
}
Response body for creating an icon:
{
 "id": "Icon ID",
 "create_vdc_id": "all"
}
Request body for modifying a service icon:
{
    "name": "{\"zh_CN\":\"testiconm\",\"en_US\":\"testiconm\"}",
    "description": "{\"zh_CN\":\"description\",\"en_US\":\"description\"}",
    "icon_id": "Icon ID"
}


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/product/v3.0/icons`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --file_name
    required    string    body    Indicates the icon name.
  --image_content
    required    string    body    Indicates the icon content, which is a base64-encoded string.
```

## Examples

```bash
hcloud ManageOneSCHCS CreateIcon --cli-profile=profileName --file_name=value --image_content=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_vdc_id": "product_vdc1",
  "id": "fde1d900ab1b4572bb5a9541de6beb41"
}
```

## Common Error Codes

No built-in error code data for this service.

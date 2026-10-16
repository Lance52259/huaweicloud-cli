# ShowProductDetails

Query the product details. All roles can perform the query.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/products/detail/{{product_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --product_id
    required    string    path    Indicates the product ID.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowProductDetails --cli-profile=profileName --product_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "catalog_id": "12345",
  "create_time": 1516840406000,
  "create_user_id": "71d8fc31f7a5489f86fb1bb5e3cb2858",
  "create_vdc_id": "all",
  "deletable_status": "normal",
  "description": "{\"zh_CN\":\"11111\",\"en_US\":\"11111\"}",
  "icon_id": "defaulticonVPC",
  "is_default": false,
  "name": "{\"en_US\":\"user-product\",\"zh_CN\":\"product\"}",
  "params": "{\"ntp_server1\": {\"ip\":\"\"}",
  "product_id": "ba026ede71354f58aa4ac6213e84ebc3",
  "publish_status": "draft",
  "region_id": "region1",
  "service_type": "vpc"
}
```

## Common Error Codes

No built-in error code data for this service.

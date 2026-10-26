# ListOrderAttachments

Query the Order Attachments.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders/{{order_id}}/attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --order_id
    required    string    path    Indicates the order ID. The ID can contain a maximum of 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ListOrderAttachments --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "attachment_id": "5fcbc73ace9240f1bb3888b688d84763",
    "attachment_name": "3fcbc73ace9240f1bb3888b688d84763",
    "attachment_size": 100000,
    "attachment_type": "ecs",
    "create_time": "1525555555",
    "delete_flag": 0
  }
]
```

## Common Error Codes

No built-in error code data for this service.

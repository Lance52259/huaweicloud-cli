# ListOrderAttachments

Query the Order Attachments.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders/{{order_id}}/attachments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

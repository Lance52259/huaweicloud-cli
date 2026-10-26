# ListOrderRecords

Query the Order Handling Records.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX/records
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders/{{order_id}}/records`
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
hcloud ManageOneSCHCS ListOrderRecords --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "action": "submit",
    "comments": "this is a comments",
    "en_message": "submit order success",
    "error_code": "2323232329",
    "handle_time": "ecs",
    "handle_user_id": "3fcbc73ace9240f1bb3888b688d84763",
    "handle_user_name": "ecs001",
    "id": "5fcbc73ace9240f1bb3888b688d84763",
    "order_id": "7fcbc73ace9240f1bb3888b688d84763",
    "result": "success",
    "zh_message": "TiJaoDingDanChengGong"
  }
]
```

## Common Error Codes

No built-in error code data for this service.

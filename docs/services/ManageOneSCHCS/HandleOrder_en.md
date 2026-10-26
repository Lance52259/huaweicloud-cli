# HandleOrder

Handling the order.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxxx" -H 'Content-Type:application/json;charset=utf8' -X POST -d'{json}'  https://accessip:port/rest/order/v3.0/orders/20231123062606119246823/action
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/order/v3.0/orders/{{order_id}}/action`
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
  --action
    required    string    body    Indicates the order operation type. Value modify indicates modifying and resubmitting an order(Body is the same as submmiting order). Value recall indicates recalling an order. Value close indicates closing an order. Value retry indicates retrying an order after a failure.Value submitExecute indicates submitting to execute an order.Value submitApproval indicates submitting to approval an order.Value remind indicates reminding approval.Value forceClose indicates closing an order.
```

## Examples

```bash
hcloud ManageOneSCHCS HandleOrder --cli-profile=profileName --order_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

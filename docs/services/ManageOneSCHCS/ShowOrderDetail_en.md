# ShowOrderDetail

Query the order details.
The sample of curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders/{{order_id}}`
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
  --sensitive_type
    optional    string    query    Indicates the sensitive information type. The value can be phone or email.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowOrderDetail --cli-profile=profileName --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_infra_id": "tgthj73ace9240f1bb3888b688d8jk76",
  "comments": "this is a desc for the order",
  "complete_time": "12312312313131313",
  "contract_number": "xxx",
  "create_time": "122312312312313",
  "email": "xxx",
  "implement_time": "12312312312312",
  "order_id": "5fcbc73ace9240f1bb3888b688d84763",
  "params": "{CPU:4, memory:8}",
  "phone": "xxx",
  "product_defination_params": "{az:global-01, dc:dc-01}",
  "product_id": "4n23c73ace9240f1bb3888b688d8ww09",
  "service_type": "ecs",
  "status": "executing",
  "tenancy": "2017-12-12 12:00:03",
  "type": "apply",
  "user_id": "2wqbc73ace9240f1bb3888b688d84ab3",
  "user_name": "admin",
  "vdc_id": "1123c73ace9240f1bb3888b688d8wwe2"
}
```

## Common Error Codes

No built-in error code data for this service.

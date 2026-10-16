# ListOrderResources

Query the resources in an order.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxx" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders/XXX/resources
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders/{{order_id}}/resources`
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
  --limit
    required    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 100. The default value is 50.
  --start
    required    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListOrderResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListOrderResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "order_id": "value"
  },
  "query": {
    "limit": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListOrderResources --cli-profile=profileName --cli-jsonInput=request.json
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
    "action": "delete",
    "az_id": "2wqbc73ace9240f1bb3888b688d84ab3",
    "cloud_infra_id": "65cbc73ace9240f1bb3888b688dgh768",
    "en_message": "delete resources success",
    "error_code": "12312312312312",
    "id": "5fcbc73ace9240f1bb3888b688d84763",
    "order_id": "7fcbc73ace9240f1bb3888b688d84763",
    "project_id": "4wqbc73ace9240f1bb3888b688d84ab3",
    "record_time": "2017-10-29 10:11:52",
    "region_id": "0fcbc73ace9240f1bb3888b688d84763",
    "resource_id": "3fcbc73ace9240f1bb3888b688d84763",
    "resource_name": "ecs001",
    "resource_type": "ecs",
    "result": "success",
    "zh_message": "ShanChuZiYuanChengGong"
  }
]
```

## Common Error Codes

No built-in error code data for this service.

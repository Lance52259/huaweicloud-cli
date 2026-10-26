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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListOrderResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListOrderResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListOrderResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

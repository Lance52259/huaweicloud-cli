# ListV30Orders

This API is used to query the order list. This API can return the params field (in scenarios where the parameter value is too large), which has security risks. You are advised to use the GET /rest/order/v3.2/orders API instead.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET  https://accessip:port/rest/order/v3.0/orders?start=0&limit=10
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/order/v3.0/orders`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    required    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --start
    required    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
  --create_user_id
    optional    string    query    Indicates the ID of the user who creates the order. The ID can contain a maximum of 36 characters.
  --create_user_name
    optional    string    query    Indicates the name of the user who creates the order. The name can contain a maximum of 256 characters.
  --domain_id
    optional    string    query    Indicates the ID of Domain. The ID can contain a maximum of 64 characters.
  --end_time
    optional    string    query    Indicates the end time of a query. The time format is YYYY-MM-DD HH:MM:SS, for example, 2017-12-12 12:00:00.
  --extend_params
    optional    string    query    Indicates the params of a query in JSON format. The value can contain a maximum of 512 characters.The keys contains "resource_name", "resource_id".The params format is {"resource_name":xxx,"resource_id":"xxx"}.
  --order_id
    optional    string    query    Indicates the ID of the orders. The ID can contain a maximum of 36 characters.
  --order_type
    optional    string    query    Indicates the order type. Value apply indicates an application order. Value modify indicates a change order. Value delete indicates a deletion order. Value delay indicates an extension order. Value softdelete indicates an order added to the recycle bin. Value restore indicates an order restored from the recycle bin. Value subscribe indicates a subscribe order. Value unsubscribe indicates a unsubscribe order.The value can contain a maximum of 64 characters.Only one of the type and order_type parameters can be set.
  --product_name
    optional    string    query    Indicates the service name. The value can contain a maximum of 64 characters.
  --service_type
    optional    string    query    Indicates the service type. The value can contain a maximum of 32 characters.
  --service_type_value
    optional    string    query    Indicates the service type name. The value can contain a maximum of 64 characters.
  --sort_dir
    optional    string    query    Indicates the sorting criterion. The value can be asc or desc.
  --sort_key
    optional    string    query    Indicates the keyword used for sorting. values:create_time,tenancy.
  --start_time
    optional    string    query    Indicates the start time of a query. The time format is YYYY-MM-DD HH:MM:SS, for example, 2017-12-12 12:00:00.
  --status
    optional    string    query    Indicates the order status.handling,approving,processing,reSubmitting,partialSuccessed,failed,successed,closed,timeout,reProcessing,pending,unfinished,finished.
  --type
    optional    string    query    Indicates the order type. Value apply indicates an application order. Value modify indicates a change order. Value delete indicates a deletion order. Value delay indicates an extension order. Value softdelete indicates an order added to the recycle bin. Value restore indicates an order restored from the recycle bin. Value snapshot indicates a snapshot order. The type of Service Operate defined type.The value can contain a maximum of 64 characters.
  --vdc_id
    optional    string    query    Indicates the ID of the VDC on which the user is performing the operation. The ID can contain a maximum of 36 characters.
  --vdc_value
    optional    string    query    Indicates the vdc name. The value can contain a maximum of 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListV30Orders --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListV30Orders --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "create_user_id": "value",
    "create_user_name": "value",
    "domain_id": "value",
    "end_time": "value",
    "extend_params": "value",
    "limit": "value",
    "order_id": "value",
    "order_type": "value",
    "product_name": "value",
    "service_type": "value",
    "service_type_value": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "status": "value",
    "type": "value",
    "vdc_id": "value",
    "vdc_value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListV30Orders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orders": [
    {
      "cloud_infra_id": "56jkc73ace9240f1bb3888b688d8fgnh",
      "comments": "this is a desc for the order",
      "complete_time": "12312312313131313",
      "contract_number": "ecs",
      "create_time": "122312312312313",
      "implement_time": "12312312312312",
      "order_id": "5fcbc73ace9240f1bb3888b688d84763",
      "params": "{CPU:4, memory:8}",
      "product_defination_params": "{az:global-01, dc:dc-01}",
      "product_id": "4n23c73ace9240f1bb3888b688d8ww09",
      "service_type": "ecs",
      "status": "executing",
      "tenancy": "3600",
      "type": "apply",
      "user_id": "2wqbc73ace9240f1bb3888b688d84ab3",
      "user_name": "admin",
      "vdc_id": "1123c73ace9240f1bb3888b688d8wwe2"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

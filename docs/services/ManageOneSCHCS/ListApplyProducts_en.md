# ListApplyProducts

Query the list of products that can be applied for. All roles can perform the query.
1. Services that can be requested are associated with VDCs. For a resource space assigned by an upper-level VDC to a lower-level VDC, when you query the list of the services that can be requested, the list of services that can be requested in the VDC where the resource space was created is queried. Therefore, a service brought online in the resource space in the lower-level VDC is not displayed in the list of services that can be requested.
2. In addition, the service brought online in a lower-level VDC is not displayed in the VDC where the resource space was created. Services brought online in a lower-level VDC are only displayed in the list of services that can be requested after a resource space is created in the region associated with the lower-level VDC.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/apply/products`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    required    string    query    Indicates the number of pages range 1 to 999.
  --service_type
    required    string    query    Indicates the service type.
  --start
    required    string    query    Indicates the page number range 1 to 999999.
  --filter_key
    optional    string    query    Indicates the Filter Key,the value is determined by the key in the json parameter in params, for example flavor_id, os_type, cpu, etc.
  --filter_values
    optional    string    query    Indicates the  Filter Values, for example flavor_id1,flavor_id2.
  --is_jumpaddress
    optional    string    query    Indicates whether a redirection address is required,true:Needs,false:Doesn't need.
  --name
    optional    string    query    Indicates the product name.
  --product_id
    optional    string    query    Indicates the product ID.
  --product_type
    optional    string    query    Indicates the product type.
  --project_id
    optional    string    query    Indicates the Project ID.
  --region_id
    optional    string    query    Indicates the ID of the region that a product belongs to.
  --resource_pool_condition
    optional    string    query    Indicates the parameter of the ResourcePool,the value is a JSON character string in tile mode. For example [{"resourcePoolId":"resourcepoolId1","azIdList":["azId1","azId2"]}].
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListApplyProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListApplyProducts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "filter_key": "value",
    "filter_values": "value",
    "is_jumpaddress": "value",
    "limit": "value",
    "name": "value",
    "product_id": "value",
    "product_type": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_pool_condition": "value",
    "service_type": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListApplyProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "products": [
    {
      "catalog_id": "catalogId1",
      "create_time": 1516244963000,
      "create_user_id": "user1",
      "create_vdc_id": "all",
      "deletable_status": "normal",
      "description": "{\"zh_CN\":\"2222\",\"en_US\":\"2222\"}",
      "icon_id": "iconId1",
      "is_default": true,
      "name": "{\"zh_CN\":\"ECSproductxxxxxx2\",\"en_US\":\"productECS2\"}",
      "params": "{\"ntp_server1\": {\"ip\":\"\"}}",
      "product_id": "2",
      "publish_status": "publish",
      "region_id": "region1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

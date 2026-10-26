# ListProducts

Query the product list. Different product lists are visible to different roles.
1. Query a specified service based on parameters.
2. The services in the draft state can only be viewed by their creators.
3. Operation administrators create and publish the services visible to all users.
4. Operation administrators create and publish the service visible only to operation administrators and specified tenants.
5. Tenant administrators create and publish the services visible to all users on the portal for tenants.
6. Tenant administrators create and publish the services visible to specified users on the portal for tenants.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/products`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --limit
    required    string    query    In earlier versions, the limit ranges from 0 to 9999. However, if the limit is too large, performance problems may occur. You are advised to set the limit to 100.
  --start
    required    string    query    Indicates the page number range 1 to 100000.
  --catalog_id
    optional    string    query    Indicates the catalog ID.
  --is_dafault
    optional    string    query    Default Service, true:Default Service,false:non-default service.
  --name
    optional    string    query    Indicates the product name.
  --online_vdc_id
    optional    string    query    Online vdc id.
  --project_id
    optional    string    query    The Project ID。
  --region_id
    optional    string    query    Indicates the ID of the region that a product belongs to.
  --service_type
    optional    string    query    Indicates the service type, defined by service,for example ecs,evs.
  --service_vendor
    optional    string    query    service vendor.
  --status
    optional    string    query    Indicates the product status, including Draft(draft), Unpublished(unpublish), Published(publish), Online(online), and Offline(offline).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListProducts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "catalog_id": "value",
    "is_dafault": "value",
    "limit": "value",
    "name": "value",
    "online_vdc_id": "value",
    "project_id": "value",
    "region_id": "value",
    "service_type": "value",
    "service_vendor": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "products": [
    {
      "approval": null,
      "catalog_id": "1",
      "create_time": 1517266516000,
      "create_user_id": "da9e4a4abb09495387bbab47b1b1eac4",
      "create_vdc_id": "all",
      "deletable_status": "normal",
      "description": "{\"zh_CN\":\"description\",\"en_US\":\"description\"}",
      "icon_id": "defaulticonecs",
      "is_default": false,
      "name": "{\"en_US\":\"ecs product2\",\"zh_CN\":\"ecs product2\"}",
      "online_scope": "[{\"vdcName\":\"xq1227\",\"vdcId\":\"70fb761d-7f70-4f25-9172-6cc42ee5f90c\"},{\"vdcName\":\"gmpvdc\",\"vdcId\":\"756a2739-dbe5-4249-a317-d3c2aa2fae90\"},{\"vdcName\":\"dhxvdc\",\"vdcId\":\"f7ecc57f-5cec-420d-821f-9ae46223e1df\"}]",
      "online_status": "offline",
      "params": "{\"a\":\"111\",\"b\":\"222\"}",
      "price": null,
      "product_id": "0401c42c667e4c4cbafa57d7ad19bfab",
      "publish_scope": "[{\"vdcName\":\"xq1227\",\"vdcId\":\"70fb761d-7f70-4f25-9172-6cc42ee5f90c\"},{\"vdcName\":\"gmpvdc\",\"vdcId\":\"756a2739-dbe5-4249-a317-d3c2aa2fae90\"},{\"vdcName\":\"dhxvdc\",\"vdcId\":\"f7ecc57f-5cec-420d-821f-9ae46223e1df\"}]",
      "publish_status": "partial_publish",
      "region_id": "region1",
      "service_type": "ecs"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.

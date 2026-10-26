# CreateProduct

Preconfigure cloud service products, or create products on pages.

1. The /product/v3.0/products API is only used to register basic service information. It is not used to register service information such as actions (optional approval items for publishing and bringing online services), endpoints (for redirections from the service catalog), catalogs (categories in the service catalog), and links (for redirections from the service catalog of Cloud Federation with HCS). It is recommended that the /rest/product/v3.1/products POST API be used.

2. After a service is created using the v3.0 API, you can register service approval items using the /rest/product/v3.0/support-actions POST API. The modify-actions API is recommended.

Request example:
{ 
    "service_type":"ecs", 
    "action":"apply", 
    "region_id": "cn-west-1"
}

Response example:
{
"result": true
}

3. The /rest/product/v3.0/support-actions DELETE API can be used to delete service approval items.
The modify-actions API is recommended.
Request example: Delete a specified approval item of the service.
/rest/product/v3.0/support-actions?service_type=others-1656319918270&action=apply&region_id=cn-global-137

Request example: Delete all approval items of the service.
/rest/product/v3.0/support-actions?service_type=others-1656319918270

4. The /rest/product/v3.0/modify-actions POST API can be used to modify service approval items.
The API adds or deletes not only service approval items but also approval processes associated with services. It is recommended that the API be used to add or delete approval items.
Request example:
{ 
"modify_type":"add", 
"service_type":"others-1656319918270", 
"action":"apply", 
"region_id": "cn-global-137"
}
Request example:
{ 
"modify_type":"delete", 
"service_type":"others-1656319918270", 
"action":"apply", 
"region_id": "cn-global-137"
}


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/product/v3.0/products`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --catalog_id
    required    string    body    Indicates the catalog ID.
  --description
    required    string    body    Indicates the Product description, value JSON format string, the name length of each language is not more than 1024 characters, for example: {"zh_CN":"description","en_US":"description"}.
  --name
    required    string    body    Indicates the Product name, the value of the JSON format string, the name length of each language is not more than 64 characters, for example: {"zh_CN":"ecs","en_US":"ecs1"}.
  --params
    required    string    body    Indicates the product specifications parameters.
  --region_id
    required    string    body    Indicates the Region ID.
  --service_type
    required    string    body    Indicates the service type.
  --approval_parameter_mode
    optional    string    body    approval parameter mode.
  --az_id
    optional    string    body    Indicates the Available zone ID.
  --charge_user
    optional    string    body    charge user.
  --console_apply_url
    optional    string    body    Go to Application Link.
  --console_create_url
    optional    string    body    Go to Create Link.
  --console_delete_url
    optional    string    body    Go to Delete Link.
  --console_detail_url
    optional    string    body    Go to Details Link.
  --console_modify_url
    optional    string    body    Go to Modify Link.
  --custom_catalog_id
    optional    string    body    The custom catalog id.
  --custom_catalog_info
    optional    string    body    The custom catalog info.
  --icon_id
    optional    string    body    Indicates the icon ID.
  --is_default
    optional    boolean    body    Indicates whether a product is a preconfigured product.
  --is_register_process_control_point
    optional    boolean    body    Register Process Control Point.
  --product_type
    optional    string    body    Indicates the product type.
  --project_id
    optional    string    body    Indicates the Project ID.
  --register_service_type
    optional    string    body    Registered cloud service type.
  --resource_pool_id
    optional    string    body    Indicates the Resource Pool ID.
  --secret_params
    optional    string    body    Indicates the product secret parameters.
  --service_vendor
    optional    string    body    service vendor, consisting of Chinese, uppercase and lowercase English characters, numbers, spaces, parentheses, hyphens, underscores and dots, and the length range is 0~64, which cannot begin or end with a space
  --support_user
    optional    string    body    support user.
  --version
    optional    string    body    The version number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateProduct --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approval_parameter_mode": "value",
    "az_id": "value",
    "catalog_id": "value",
    "charge_user": "value",
    "console_apply_url": "value",
    "console_create_url": "value",
    "console_delete_url": "value",
    "console_detail_url": "value",
    "console_modify_url": "value",
    "custom_catalog_id": "value",
    "custom_catalog_info": "value",
    "description": "value",
    "icon_id": "value",
    "is_default": true,
    "is_register_process_control_point": true,
    "name": "value",
    "params": "value",
    "product_type": "value",
    "project_id": "value",
    "region_id": "value",
    "register_service_type": "value",
    "resource_pool_id": "value",
    "secret_params": "value",
    "service_type": "value",
    "service_vendor": "value",
    "support_user": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "product_id": "f038b65254ef48249e304e9a3d870da0"
}
```

## Common Error Codes

No built-in error code data for this service.

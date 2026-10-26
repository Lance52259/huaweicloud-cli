# ModifyProduct

Modify the product attributes, such as the name, description, and icon.
1. Only the services in the draft or unpublished state can be modified.
2. Attributes of the services in the draft state can only be modified by their creators.
3. Attributes of the services in the unpublished state can be modified by users at the same levels as the VDCs that the services belong to.
4. If is_default of a service is set to true (a default service), the params (specifications) of the service cannot be modified.
5. The endpoint attribute of other services whose service_type value starts with others- can be modified.
6. The following fields can be modified using the service modification API:
    name, description, icon_id, params, secret_params, resource_pool_id, az_id,
    project_id, product_type, catalog_id, custom_catalog_id, version, support_user, approval_parameter_mode, charge_user, service_vendor, endpoint
7. API request example:
{
    "name": "{\"zh_CN\":\"testname\",\"en_US\":\"testname\"}",
    "description": "{\"zh_CN\":\"testdescription\",\"en_US\":\"testdescription\"}",
    "icon_id": "defaulticonelb",
    "params": "{\"region_id\":\"cn-global-137\",\"isHana\":false,\"availableZone\":{\"availableZoneId\":\"fsp137.type1\",\"isLocked\":true,\"azName\":\"testAzName\",\"azType\":\"KVM\",\"isArm\":false},\"is_support_disaster\":{\"isDisaster\":\"userDefine\",\"isLocked\":true},\"hostSpecType\":{\"hostSpecServiceType\":\"normal\",\"isLocked\":true},\"flavor\":{\"flavorRef\":\"072b7141-9c85-435f-b0ce-0bc8ed22533a\",\"isLocked\":true},\"root_volume\":{\"volumetype\":\"IPSAN\",\"isLocked\":true,\"volumeName\":\"IPSAN_SATA\"},\"image\":{\"imageRef\":\"8944238f-0b8c-4d7a-854b-aa09583df9a1\",\"isLocked\":true},\"cloudArea\":{\"isLocked\":true}}",
 "catalog_id":"1",
 "approval_parameter_mode":"param",
 "endpoint":"xxx"
}

API response example:
{
    "result": true
}


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/product/v3.0/products/{{product_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --product_id
    required    string    path    Indicates the product ID.
  --description
    required    string    body    Indicates the Product description, value JSON format string, the name length of each language is not more than 1024 characters, for example: {"zh_CN":"description","en_US":"description"}.
  --name
    required    string    body    Indicates the Product name, the value of the JSON format string, the name length of each language is not more than 64 characters, for example: {"zh_CN":"ecs","en_US":"ecs1"}.
  --approval_parameter_mode
    optional    string    body    approval parameter mode.
  --az_id
    optional    string    body    Indicates the Available zone ID.
  --catalog_id
    optional    string    body    Indicates the catalog ID.
  --charge_user
    optional    string    body    charge user.
  --custom_catalog_id
    optional    string    body    The custom catalog id.
  --endpoint
    optional    string    body    endpoint.
  --icon_id
    optional    string    body    Indicates the icon ID.
  --params
    optional    string    body    Indicates the product specifications parameters.
  --product_type
    optional    string    body    Indicates the product type.
  --project_id
    optional    string    body    Indicates the Project ID.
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

Run `hcloud ManageOneSCHCS ModifyProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyProduct --skeleton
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
    "custom_catalog_id": "value",
    "description": "value",
    "endpoint": "value",
    "icon_id": "value",
    "name": "value",
    "params": "value",
    "product_type": "value",
    "project_id": "value",
    "resource_pool_id": "value",
    "secret_params": "value",
    "service_vendor": "value",
    "support_user": "value",
    "version": "value"
  },
  "path": {
    "product_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ModifyProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true
}
```

## Common Error Codes

No built-in error code data for this service.

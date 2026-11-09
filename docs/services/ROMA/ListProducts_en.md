# ListProducts

This API is used to query products.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/products`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    optional    string    query    Application ID.
  --app_name
    optional    string    query    Application name.
  --created_date_end
    optional    integer    query    Creation end time. The format is timestamp(ms) and the UTC time zone is used.
  --created_date_start
    optional    integer    query    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  --created_user_name
    optional    string    query    This API is used to create a user.
  --device_type
    optional    string    query    Device type of a product. The default value is Default.
  --id
    optional    string    query    Product ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --manufacturer_id
    optional    string    query    Manufacturer ID.
  --manufacturer_name
    optional    string    query    Manufacturer name.
  --model
    optional    string    query    Model.
  --name
    optional    string    query    Product name.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --product_serial
    optional    string    query    Unique sequence number of a product (unique value in the system, which is used to mark a product in the topic of MQS).
  --product_type
    optional    integer    query    Product type. 0: common product (subdevices are not supported) 1: gateway product
  --protocol_type
    optional    integer    query    Protocol type of the product. 0: mqtt 2: modbus 4: opcua
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListProducts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListProducts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_name": "value",
    "created_date_end": 1,
    "created_date_start": 1,
    "created_user_name": "value",
    "device_type": "value",
    "id": "value",
    "limit": 1,
    "manufacturer_id": "value",
    "manufacturer_name": "value",
    "model": "value",
    "name": "value",
    "offset": 1,
    "product_serial": "value",
    "product_type": 1,
    "protocol_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListProducts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].app_id
    string    Application ID.
  items.[N].app_name
    string    Application name.
  items.[N].authentication.password
    string    One-model-one-secret or one-device-one-secret password. The password must contain 8 to 32 characters, including at least one digit, one uppercase letter, one lowercase letter, and one special character (~!@#$%^&*()-_=+|[{}];:<>/?).
  items.[N].authentication.user_name
    string    One-model-one-secret or one-device-one-secret username.
  items.[N].created_datetime
    integer    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  items.[N].created_user.user_id
    string    User ID (reserved).
  items.[N].created_user.user_name
    string    Username.
  items.[N].data_format
    integer    data_format 0-JSON 1-USER_DEFINED
  items.[N].description
    string    Product description, which contains a maximum of 200 characters.
  items.[N].device_type
    string    Device type of a product. The default value is Default.
  items.[N].id
    integer    Product ID.
  items.[N].last_updated_user.user_id
    string    User ID (reserved).
  items.[N].last_updated_user.user_name
    string    Username.
  items.[N].manufacturer_id
    string    Product manufacturer ID.
  items.[N].manufacturer_name
    string    Manufacturer name.
  items.[N].model
    string    Product model.
  items.[N].name
    string    Product name, which is unique in a tenant. The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  items.[N].permissions.[N]
    array<string>    Permission.
  items.[N].product_serial
    string    Unique sequence number of a product (unique value in the system, which is used to mark a product in the topic of MQS).
  items.[N].product_type
    integer    Product type. The options are as follows: 0: common (subdevices are not supported); 1: gateway.
  items.[N].protocol_type
    integer    Protocol type of the product. 0: mqtt 2: modbus 4: opcua
  items.[N].version
    string    Product version.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "app_id": "a1503e51-46f7-4d23-8617-7cb2d28dde98",
      "app_name": "app-link",
      "authentication": {
        "password": "********",
        "user_name": "4MjxbCl4q461"
      },
      "created_datetime": 1607481372416,
      "created_user": {
        "user_id": "6546435432432",
        "user_name": "user1"
      },
      "data_format": 0,
      "description": "opcua product",
      "device_type": "default",
      "id": 120671,
      "last_updated_user": {
        "user_id": "6546435432432",
        "user_name": "user1"
      },
      "manufacturer_id": "pro-opcua",
      "manufacturer_name": "pro-opcua",
      "model": "pro-opcua",
      "name": "pro-opcua",
      "permissions": [
        "read",
        "access",
        "delete",
        "modify"
      ],
      "product_serial": "Dd1bRt122894",
      "product_type": 0,
      "protocol_type": 4,
      "version": "version"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-product.search]. Parameter is [product_type]. Processor is [query].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

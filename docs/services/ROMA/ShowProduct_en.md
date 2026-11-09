# ShowProduct

This API is used to query product details.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/products/{{product_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --product_id
    required    integer    path    Product ID.
```

## Examples

```bash
hcloud ROMA ShowProduct --cli-profile=profileName --project_id=value --instance_id=value --product_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app_id
    string    Application ID.
  app_name
    string    Application name.
  authentication.password
    string    One-model-one-secret or one-device-one-secret password. The password must contain 8 to 32 characters, including at least one digit, one uppercase letter, one lowercase letter, and one special character (~!@#$%^&*()-_=+|[{}];:<>/?).
  authentication.user_name
    string    One-model-one-secret or one-device-one-secret username.
  created_datetime
    integer    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  created_user.user_id
    string    User ID (reserved).
  created_user.user_name
    string    Username.
  data_format
    integer    data_format 0-JSON 1-USER_DEFINED
  description
    string    Product description, which contains a maximum of 200 characters.
  device_type
    string    Device type of a product. The default value is Default.
  id
    integer    Product ID.
  last_updated_user.user_id
    string    User ID (reserved).
  last_updated_user.user_name
    string    Username.
  manufacturer_id
    string    Product manufacturer ID.
  manufacturer_name
    string    Manufacturer name.
  model
    string    Product model.
  name
    string    Product name, which is unique in a tenant. The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  permissions.[N]
    array<string>    Permission.
  product_serial
    string    Unique sequence number of a product (unique value in the system, which is used to mark a product in the topic of MQS).
  product_type
    integer    Product type. The options are as follows: 0: common (subdevices are not supported); 1: gateway.
  protocol_type
    integer    Protocol type of the product. 0: mqtt 2: modbus 4: opcua
  version
    string    Product version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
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
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-product.searchProductDetails]. Parameter is [product_id]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID ff38023c-0854-4779-847d-72528e1f5da5 is correct.",
  "requestId": "72b07918-f6a2-4721-81bf-f3fd5486025e-1619663576836-cnnorth7a-P-romalink-service01"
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

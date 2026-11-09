# CreateProduct

This API is used to create a product.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/link/instances/{{instance_id}}/products`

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
    required    string    body    Application ID.
  --manufacturer_id
    required    string    body    Product manufacturer ID.
  --manufacturer_name
    required    string    body    Manufacturer name.
  --model
    required    string    body    Product model.
  --name
    required    string    body    Product name, which is unique in a tenant. The value can contain a maximum of 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --product_type
    required    integer    body    Product type. The options are as follows: 0: common (subdevices are not supported); 1: gateway.
  --protocol_type
    required    integer    body    Protocol type of the product. 0: mqtt 2: modbus 4: opcua
  --data_format
    optional    integer    body    Product data format. 0: JSON 1: USER_DEFINED
  --description
    optional    string    body    Product description, which contains a maximum of 200 characters.
  --device_type
    optional    string    body    Device type of a product. The default value is Default.
  --template_id
    optional    integer    body    ID of the associated product template. This parameter must be specified if a product template is used to create a product. Otherwise, leave this parameter empty. The value is automatically rounded down.
  --version
    optional    string    body    Model version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateProduct --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateProduct --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_id": "string",
    "data_format": 0,
    "description": "string",
    "device_type": "string",
    "manufacturer_id": "string",
    "manufacturer_name": "string",
    "model": "string",
    "name": "string",
    "product_type": 0,
    "protocol_type": 0,
    "template_id": 0,
    "version": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateProduct --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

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
  "error_code": "ROMA.00110001",
  "error_msg": "The parameter does not meet verification rules: [name:Can not be empty, manufacturer_name:Can not be empty, manufacturer_id:Can not be empty, product_type:must not be null, app_id:must not be empty, model:Can not be empty]",
  "requestId": "b728949c-dfb5-4277-b54e-7c05e1b0b598-1619663322828-cnnorth7a-P-romalink-service01"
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

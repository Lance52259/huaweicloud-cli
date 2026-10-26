# CreateElasticResourcePool

This API is used to create an elastic resource pool.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/elastic-resource-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --elastic_resource_pool_name
    required    string    body    Name of a new elastic resource pool. The name can contain only digits, lowercase letters, and underscores (_), but cannot contain only digits or start with an underscore (_). Length range: 1 to 128 characters.
  --max_cu
    required    integer    body    The value of max_cu is greater than or equal to the maximum CU of any queue in the elastic resource pool. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
  --min_cu
    required    integer    body    min_cu is greater than or equal to the sum of the minimum CUs of all queues in the elastic resource pool and less than or equal to max_cu. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
  --charging_mode
    optional    integer    body    Billing mode
    The value **1** indicates pay-per-use.
  --cidr_in_vpc
    optional    string    body    VPC CIDR associated with the virtual cluster. If this parameter is not specified, the default value **172.16.0.0//12** is used.
  --description
    optional    string    body    Description. The value can contain a maximum of 256 characters.
  --enterprise_project_id
    optional    string    body    Enterprise ID. If this parameter is left blank, the default value 0 is used.
  --ipv6_enable
    optional    boolean    body    Is IPv6 enabled. After enabling IPv6, IPv6 network segments will be automatically allocated to the resource pool, and custom IPv6 network segments are not currently supported. Once this function is enabled, it cannot be turned off.
  --label.{*}
    optional    string    body    Specifies the elastic resource pool attribute field. The resource pool of the standard edition is used by default. {"spec":"basic"} indicates the basic edition resource pool. {"billing_spec_code":"developer"}: indicates the developer resource pool. Currently, other attribute settings are not supported.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateElasticResourcePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateElasticResourcePool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "charging_mode": 1,
    "cidr_in_vpc": "value",
    "description": "value",
    "elastic_resource_pool_name": "value",
    "enterprise_project_id": "value",
    "ipv6_enable": true,
    "label": {
      "{*}": "value"
    },
    "max_cu": 1,
    "min_cu": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateElasticResourcePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  elastic_resource_pool_name
    string    Name of the created elastic resource pool.
  is_success
    boolean    Whether the request is successful.
  message
    string    Response messages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "elastic_resource_pool_name": "string",
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "max cu or min cu must be a multiple of 16."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "DLI.0003",
  "error_msg": "Forbidden"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DLI.0999",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

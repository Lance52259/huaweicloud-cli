# CreatePeriodElasticResourcePoolOrder

Creating a Yearly/Monthly Elastic Resource Pool

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v3/{{project_id}}/orders/elastic-resource-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --charging_mode
    required    integer    body    The number of yearly/monthly elastic resource pools must be 2.
  --elastic_resource_pool_name
    required    string    body    "Specifies the name of the new elastic resource pool. The name can contain only digits,  lowercase letters, and underscores (_), but cannot start with an underscore or contain only digits. The value is a string of 1 to 128 characters."
  --max_cu
    required    integer    body    The value of max_cu is greater than or equal to the maximum CU of any queue in the elastic resource pool. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
  --min_cu
    required    integer    body    min_cu is greater than or equal to the sum of the minimum CUs of all queues in the elastic resource pool and less than or equal to max_cu. The minimum value of an elastic resource pool of the standard edition is 64, and the maximum value is 32000 . The minimum value of an elastic resource pool of the basic edition is 16 and the maximum value is 64.
  --period_type
    required    string    body    Yearly/Monthly type. The options are year and month.
  --auto_renew
    optional    boolean    body    Whether to enable auto-renewal. The default value is false.
  --cidr_in_vpc
    optional    string    body    Specifies the VPC CIDR associated with the virtual cluster. If this parameter is not specified, the default value is 172.16.0.0//12
  --description
    optional    string    body    Indicates the description information. The value can contain a maximum of 256 characters.
  --enterprise_project_id
    optional    string    body    Specifies the enterprise project ID. The value 0 indicates the default enterprise project.
    
    Description:
    Users who have enabled Enterprise Management can bind this parameter to a specified project.
  --label.{*}
    optional    string    body    Specifies the elastic resource pool attribute field. The resource pool of the standard edition is used by default. {"spec":"basic"} indicates the basic edition resource pool. {"billing_spec_code":"developer"}: indicates the developer resource pool. Currently, other attribute settings are not supported.
  --period_num
    optional    integer    body    Number of periods. The default value is 1.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreatePeriodElasticResourcePoolOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreatePeriodElasticResourcePoolOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_renew": true,
    "charging_mode": 0,
    "cidr_in_vpc": "string",
    "description": "string",
    "elastic_resource_pool_name": "string",
    "enterprise_project_id": "string",
    "label": {
      "{*}": "value"
    },
    "max_cu": 0,
    "min_cu": 0,
    "period_num": 0,
    "period_type": "year",
    "tags": [
      {
        "key": "string",
        "value": "string"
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
hcloud DLI CreatePeriodElasticResourcePoolOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    -
  message
    string    -
  order_id
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "",
  "order_id": "123456"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

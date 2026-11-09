# CreateApi

Create an API.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_type
    optional    string    body    -
  --auth_type
    optional    string    body    -
  --backend_config.backend_paras.[N].backend_para_name
    optional    string    body    Backend parameter
  --backend_config.backend_paras.[N].name
    optional    string    body    API request parameter
  --backend_config.backend_paras.[N].position
    optional    string    body    Parameter location
  --backend_config.constant_paras.[N].description
    optional    string    body    Constant parameter description
  --backend_config.constant_paras.[N].name
    optional    string    body    Constant parameter name
  --backend_config.constant_paras.[N].position
    optional    string    body    Constant parameter location
  --backend_config.constant_paras.[N].type
    optional    string    body    Constant parameter type
  --backend_config.constant_paras.[N].value
    optional    string    body    Constant parameter value
  --backend_config.host
    optional    string    body    Backend host
  --backend_config.path
    optional    string    body    Backend request path
  --backend_config.protocol
    optional    string    body    Backend request protocol type
  --backend_config.timeout
    optional    integer    body    Backend timeout duration
  --backend_config.type
    optional    string    body    Backend request type
  --body
    optional    string    body    Description of the request body. This parameter is used only by registration APIs.
  --catalog_id
    optional    string    body    Catalog ID
  --data_mask_paras.[N].algorithm_name
    optional    string    body    Indicates the algorithm name.
  --data_mask_paras.[N].algorithm_parameters
    optional    string    body    Parameter.
  --data_mask_paras.[N].algorithm_type
    optional    string    body    Indicates the algorithm type.
  --data_mask_paras.[N].column_name
    optional    string    body    Sensitive field.
  --data_mask_paras.[N].en_name
    optional    string    body    Indicates the algorithm name.
  --data_mask_paras.[N].failure_policy
    optional    string    body    -
  --data_mask_switch
    optional    boolean    body    Indicates whether to enable data anonymization.
  --datasource_config.access_mode
    optional    string    body    Data access mode
  --datasource_config.access_type
    optional    string    body    Data access type
  --datasource_config.backend_paras.[N].condition
    optional    string    body    Operator
  --datasource_config.backend_paras.[N].mapping
    optional    string    body    Mapping field
  --datasource_config.backend_paras.[N].name
    optional    string    body    Parameter name
  --datasource_config.connection_id
    optional    string    body    Data connection ID
  --datasource_config.connection_name
    optional    string    body    Data connection name
  --datasource_config.database
    optional    string    body    Database name
  --datasource_config.datatable
    optional    string    body    Data table name
  --datasource_config.order_paras.[N].description
    optional    string    body    Sorting parameter description.
  --datasource_config.order_paras.[N].field
    optional    string    body    Parameter field
  --datasource_config.order_paras.[N].name
    optional    string    body    Sorting parameter name
  --datasource_config.order_paras.[N].optional
    optional    boolean    body    Whether the parameter is optional
  --datasource_config.order_paras.[N].order
    optional    integer    body    Sequence of sorting parameters
  --datasource_config.order_paras.[N].sort
    optional    string    body    Sorting method
  --datasource_config.pagination
    optional    string    body    -
  --datasource_config.queue
    optional    string    body    DLI queue name
  --datasource_config.response_paras.[N].description
    optional    string    body    Parameter description
  --datasource_config.response_paras.[N].example_value
    optional    string    body    Example value
  --datasource_config.response_paras.[N].field
    optional    string    body    Bound table field
  --datasource_config.response_paras.[N].name
    optional    string    body    Parameter name
  --datasource_config.response_paras.[N].type
    optional    string    body    Parameter type
  --datasource_config.sql
    optional    string    body    SQL statement in script mode
  --datasource_config.table_id
    optional    string    body    Data table ID
  --datasource_config.total_size_sql
    optional    string    body    Indicates the SQL statement for calculating the total number of records.
  --datasource_config.type
    optional    string    body    Data source type
  --datasource_config_list.[N].access_mode
    optional    string    body    Data access mode
  --datasource_config_list.[N].access_type
    optional    string    body    Data access type
  --datasource_config_list.[N].backend_paras.[N].condition
    optional    string    body    Operator
  --datasource_config_list.[N].backend_paras.[N].mapping
    optional    string    body    Mapping field
  --datasource_config_list.[N].backend_paras.[N].name
    optional    string    body    Parameter name
  --datasource_config_list.[N].connection_id
    optional    string    body    Data connection ID
  --datasource_config_list.[N].connection_name
    optional    string    body    Data connection name
  --datasource_config_list.[N].database
    optional    string    body    Database name
  --datasource_config_list.[N].datatable
    optional    string    body    Data table name
  --datasource_config_list.[N].order_paras.[N].description
    optional    string    body    Sorting parameter description.
  --datasource_config_list.[N].order_paras.[N].field
    optional    string    body    Parameter field
  --datasource_config_list.[N].order_paras.[N].name
    optional    string    body    Sorting parameter name
  --datasource_config_list.[N].order_paras.[N].optional
    optional    boolean    body    Whether the parameter is optional
  --datasource_config_list.[N].order_paras.[N].order
    optional    integer    body    Sequence of sorting parameters
  --datasource_config_list.[N].order_paras.[N].sort
    optional    string    body    Sorting method
  --datasource_config_list.[N].pagination
    optional    string    body    -
  --datasource_config_list.[N].queue
    optional    string    body    DLI queue name
  --datasource_config_list.[N].response_paras.[N].description
    optional    string    body    Parameter description
  --datasource_config_list.[N].response_paras.[N].example_value
    optional    string    body    Example value
  --datasource_config_list.[N].response_paras.[N].field
    optional    string    body    Bound table field
  --datasource_config_list.[N].response_paras.[N].name
    optional    string    body    Parameter name
  --datasource_config_list.[N].response_paras.[N].type
    optional    string    body    Parameter type
  --datasource_config_list.[N].sql
    optional    string    body    SQL statement in script mode
  --datasource_config_list.[N].table_id
    optional    string    body    Data table ID
  --datasource_config_list.[N].total_size_sql
    optional    string    body    Indicates the SQL statement for calculating the total number of records.
  --datasource_config_list.[N].type
    optional    string    body    Data source type
  --description
    optional    string    body    API description
  --groovy_content
    optional    string    body    Groovy text, which is used only by Groovy APIs.
  --log_flag
    optional    boolean    body    Whether to enable access logs
  --manager
    optional    string    body    API Reviewer.
  --name
    optional    string    body    API name
  --path
    optional    string    body    API Path
  --protocol
    optional    string    body    -
  --publish_type
    optional    string    body    -
  --request_paras.[N].default_value
    optional    string    body    Default value
  --request_paras.[N].description
    optional    string    body    Parameter description
  --request_paras.[N].example_value
    optional    string    body    Instance value
  --request_paras.[N].name
    optional    string    body    Parameter name
  --request_paras.[N].necessary
    optional    boolean    body    Whether the parameter is mandatory
  --request_paras.[N].position
    optional    string    body    Parameter location
  --request_paras.[N].support_null
    optional    boolean    body    NULL values are supported.
  --request_paras.[N].type
    optional    string    body    Parameter type
  --request_type
    optional    string    body    -
  --retention_period
    optional    integer    body    Minimum retention period, in hours.
  --tags.[N]
    optional    array<string>    body    tag
  --visibility
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateApi --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_type": "API_SPECIFIC_TYPE_CONFIGURATION",
    "auth_type": "APP",
    "backend_config": {
      "backend_paras": [
        {
          "backend_para_name": "string",
          "name": "string",
          "position": "REQUEST_PARAMETER_POSITION_PATH"
        }
      ],
      "constant_paras": [
        {
          "description": "string",
          "name": "string",
          "position": "REQUEST_PARAMETER_POSITION_PATH",
          "type": "REQUEST_PARAMETER_TYPE_NUMBER",
          "value": "string"
        }
      ],
      "host": "string",
      "path": "string",
      "protocol": "PROTOCOL_TYPE_HTTP",
      "timeout": 0,
      "type": "REQUEST_TYPE_POST"
    },
    "body": "string",
    "catalog_id": "string",
    "data_mask_paras": [
      {
        "algorithm_name": "string",
        "algorithm_parameters": "string",
        "algorithm_type": "string",
        "column_name": "string",
        "en_name": "string",
        "failure_policy": "SKIP"
      }
    ],
    "data_mask_switch": true,
    "datasource_config": {
      "access_mode": "SQL",
      "access_type": "SCRIPT",
      "backend_paras": [
        {
          "condition": "CONDITION_TYPE_EQ",
          "mapping": "string",
          "name": "string"
        }
      ],
      "connection_id": "string",
      "connection_name": "string",
      "database": "string",
      "datatable": "string",
      "order_paras": [
        {
          "description": "string",
          "field": "string",
          "name": "string",
          "optional": true,
          "order": 0,
          "sort": "ASC"
        }
      ],
      "pagination": "DEFAULT",
      "queue": "string",
      "response_paras": [
        {
          "description": "string",
          "example_value": "string",
          "field": "string",
          "name": "string",
          "type": "REQUEST_PARAMETER_TYPE_NUMBER"
        }
      ],
      "sql": "string",
      "table_id": "string",
      "total_size_sql": "string",
      "type": "MYSQL"
    },
    "datasource_config_list": [
      {
        "access_mode": "SQL",
        "access_type": "SCRIPT",
        "backend_paras": [
          {
            "condition": "CONDITION_TYPE_EQ",
            "mapping": "string",
            "name": "string"
          }
        ],
        "connection_id": "string",
        "connection_name": "string",
        "database": "string",
        "datatable": "string",
        "order_paras": [
          {
            "description": "string",
            "field": "string",
            "name": "string",
            "optional": true,
            "order": 0,
            "sort": "ASC"
          }
        ],
        "pagination": "DEFAULT",
        "queue": "string",
        "response_paras": [
          {
            "description": "string",
            "example_value": "string",
            "field": "string",
            "name": "string",
            "type": "REQUEST_PARAMETER_TYPE_NUMBER"
          }
        ],
        "sql": "string",
        "table_id": "string",
        "total_size_sql": "string",
        "type": "MYSQL"
      }
    ],
    "description": "string",
    "groovy_content": "string",
    "log_flag": true,
    "manager": "string",
    "name": "string",
    "path": "string",
    "protocol": "PROTOCOL_TYPE_HTTP",
    "publish_type": "PUBLISH_TYPE_PUBLIC",
    "request_paras": [
      {
        "default_value": "string",
        "description": "string",
        "example_value": "string",
        "name": "string",
        "necessary": true,
        "position": "REQUEST_PARAMETER_POSITION_PATH",
        "support_null": true,
        "type": "REQUEST_PARAMETER_TYPE_NUMBER"
      }
    ],
    "request_type": "REQUEST_TYPE_POST",
    "retention_period": 0,
    "tags": [
      {}
    ],
    "visibility": "WORKSPACE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of a created API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "6b9e682fd6d0ef7c0f67470124b20762"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

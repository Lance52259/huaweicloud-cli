# ShowApi

This API is used to query API information.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apis/{{api_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
```

## Examples

```bash
hcloud DataArtsStudio ShowApi --cli-profile=profileName --project_id=value --workspace=value --api_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    API ID
  name
    string    API name
  group_id
    string    ID of the API group to which the API belongs for the shared version API
  description
    string    API description
  protocol
    string    Protocol for accessing the API
  publish_type
    string    Publish type, which can be public or private
  log_flag
    boolean    Whether to enable logging
  path
    string    Path for accessing the API
  host
    string    Domain name of the shared edition
  hosts.instance_id
    string    Cluster ID
  hosts.instance_name
    string    Cluster name
  hosts.intranet_host
    string    Private IP address
  hosts.external_host
    string    External IP address
  hosts.domains.[N]
    array<string>    Gateway domain name
  request_type
    string    API request type
  create_user
    string    API creator
  create_time
    integer    Creation time
  update_time
    integer    Update time
  manager
    string    API reviewer
  status
    string    API status of the shared version API
  type
    string    API type
  debug_status
    string    API debugging status of the shared version API
  publish_messages.[N].id
    string    Publish ID
  publish_messages.[N].api_id
    string    API ID
  publish_messages.[N].instance_id
    string    Cluster ID
  publish_messages.[N].instance_name
    string    Cluster name
  publish_messages.[N].api_status
    string    API status
  publish_messages.[N].api_debug
    string    API debugging status
  request_paras.[N].name
    string    Parameter name
  request_paras.[N].position
    string    Parameter location
  request_paras.[N].type
    string    Parameter type
  request_paras.[N].description
    string    Parameter description
  request_paras.[N].necessary
    boolean    Whether the parameter is mandatory
  request_paras.[N].example_value
    string    Instance value
  request_paras.[N].default_value
    string    Default value
  request_paras.[N].support_null
    boolean    NULL values are supported.
  datasource_config.type
    string    Data source type
  datasource_config.connection_name
    string    Data connection name
  datasource_config.connection_id
    string    Data connection ID
  datasource_config.database
    string    Database name
  datasource_config.datatable
    string    Data table name
  datasource_config.table_id
    string    Data table ID
  datasource_config.queue
    string    DLI queue name
  datasource_config.access_type
    string    Data access type
  datasource_config.access_mode
    string    Data access mode
  datasource_config.pagination
    string    -
  datasource_config.sql
    string    SQL statement in script mode
  datasource_config.backend_paras.[N].name
    string    Parameter name
  datasource_config.backend_paras.[N].mapping
    string    Mapping field
  datasource_config.backend_paras.[N].condition
    string    Operator
  datasource_config.response_paras.[N].name
    string    Parameter name
  datasource_config.response_paras.[N].field
    string    Bound table field
  datasource_config.response_paras.[N].type
    string    Parameter type
  datasource_config.response_paras.[N].description
    string    Parameter description
  datasource_config.response_paras.[N].example_value
    string    Example value
  datasource_config.order_paras.[N].name
    string    Sorting parameter name
  datasource_config.order_paras.[N].field
    string    Parameter field
  datasource_config.order_paras.[N].optional
    boolean    Whether the parameter is optional
  datasource_config.order_paras.[N].sort
    string    Sorting method
  datasource_config.order_paras.[N].order
    integer    Sequence of sorting parameters
  datasource_config.order_paras.[N].description
    string    Sorting parameter description.
  datasource_config.total_size_sql
    string    Indicates the SQL statement for calculating the total number of records.
  backend_config.type
    string    Backend request type
  backend_config.protocol
    string    Backend request protocol type
  backend_config.host
    string    Backend host
  backend_config.timeout
    integer    Backend timeout duration
  backend_config.path
    string    Backend request path
  backend_config.backend_paras.[N].name
    string    API request parameter
  backend_config.backend_paras.[N].position
    string    Parameter location
  backend_config.backend_paras.[N].backend_para_name
    string    Backend parameter
  backend_config.constant_paras.[N].name
    string    Constant parameter name
  backend_config.constant_paras.[N].type
    string    Constant parameter type
  backend_config.constant_paras.[N].position
    string    Constant parameter location
  backend_config.constant_paras.[N].description
    string    Constant parameter description
  backend_config.constant_paras.[N].value
    string    Constant parameter value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backend_config": {
    "backend_paras": [
      {
        "backend_para_name": "d",
        "name": "a",
        "position": "REQUEST_PARAMETER_POSITION_PATH"
      },
      {
        "backend_para_name": "e",
        "name": "b",
        "position": "REQUEST_PARAMETER_POSITION_QUERY"
      },
      {
        "backend_para_name": "f",
        "name": "c",
        "position": "REQUEST_PARAMETER_POSITION_HEADER"
      }
    ],
    "constant_paras": [
      {
        "description": "",
        "name": "g",
        "position": "REQUEST_PARAMETER_POSITION_PATH",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      },
      {
        "description": "",
        "name": "h",
        "position": "REQUEST_PARAMETER_POSITION_QUERY",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      },
      {
        "description": "",
        "name": "j",
        "position": "REQUEST_PARAMETER_POSITION_HEADER",
        "type": "REQUEST_PARAMETER_TYPE_NUMBER",
        "value": "1"
      }
    ],
    "host": "www.baidu.com",
    "path": "/testApi/{d}/{g}",
    "protocol": "PROTOCOL_TYPE_HTTP",
    "timeout": "100",
    "type": "REQUEST_TYPE_GET"
  },
  "create_time": 1579162215000,
  "datasource_config": null,
  "debug_status": "API_DEBUG_WAITING",
  "description": "",
  "group_id": "677942eeca42b85d82fcef909d8345f4",
  "host": null,
  "hosts": null,
  "id": "6b9e682fd6d0ef7c0f674701adb20762",
  "log_flag": true,
  "manager": "admin",
  "name": "testApi",
  "path": "/testApi/{a}",
  "protocol": "PROTOCOL_TYPE_HTTP",
  "publish_type": "PUBLISH_TYPE_PUBLIC",
  "request_paras": [
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "a",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_PATH",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    },
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "b",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_HEADER",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    },
    {
      "default_value": "",
      "description": "",
      "example_value": "",
      "name": "c",
      "necessary": false,
      "position": "REQUEST_PARAMETER_POSITION_QUERY",
      "type": "REQUEST_PARAMETER_TYPE_NUMBER"
    }
  ],
  "request_type": "REQUEST_TYPE_POST",
  "status": "API_STATUS_CREATED",
  "type": "API_SPECIFIC_TYPE_CONFIGURATION",
  "update_time": 1579162691000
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

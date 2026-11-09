# ShowConfiguration

Obtain information about a specified parameter template.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    Parameter template ID.
```

## Examples

```bash
hcloud DDM ShowConfiguration --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_parameters.[N].description
    string    Parameter description.
  configuration_parameters.[N].name
    string    Parameter name.
  configuration_parameters.[N].readonly
    boolean    Whether the parameter is read-only. The value can be:
    
    false: indicates that the parameter is not read-only.
    true: indicates that the parameter is read-only.
  configuration_parameters.[N].restart_required
    boolean    Whether a restart is required. The value can be:
    
    false: indicates that a restart is not required.
    true: indicates that a restart is required.
  configuration_parameters.[N].type
    string    Parameter type. The value can be string, integer, boolean, list, or float.
  configuration_parameters.[N].value
    string    Parameter value.
  configuration_parameters.[N].value_range
    string    Indicates the parameter value range. If the type is integer, the value is 0 or 1. If the type is boolean, the value is true or false.
  created
    string    Creation time. The format is yyyy-MM-ddTHH:mm:ssZ.
    
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
  datastore_name
    string    Database name.
  description
    string    Description.
  id
    string    Parameter template ID.
  name
    string    Parameter template name.
  updated
    string    Update time. The format is yyyy-MM-ddTHH:mm:ssZ.
    
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_parameters": [
    {
      "description": "auto_increment_increment and auto_increment_offset are intended for use with master-to-master replication, and can be used to control the operation of AUTO_INCREMENT columns.",
      "name": "auto_increment_increment",
      "readonly": true,
      "restart_required": false,
      "type": "integer",
      "value": "1",
      "value_range": "1-65535"
    },
    {
      "description": "The autocommit mode. If set to ON, all changes to a table take effect immediately. If set to OFF, you must use COMMIT to accept a transaction or ROLLBACK to cancel it. ",
      "name": "autocommit",
      "readonly": true,
      "restart_required": false,
      "type": "boolean",
      "value": "ON",
      "value_range": "ON|OFF"
    }
  ],
  "created": "2020-05-05T04:40:51+0800",
  "datastore_name": "ddm",
  "description": "Default parameter group for ddm-test",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
  "name": "default-ddm-test",
  "updated": "2020-05-05T04:40:51+0800"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowConfiguration

This API is used to obtain parameters of a specified parameter template.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{config_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --config_id
    required    string    path    Parameter template ID
```

## Examples

```bash
hcloud RDS ShowConfiguration --cli-profile=profileName --project_id=value --config_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
      "description": "The autocommit mode. If set to ON, all changes to a table take effect immediately. If set to OFF, you must use COMMIT to accept a transaction or ROLLBACK to cancel it.",
      "name": "autocommit",
      "readonly": true,
      "restart_required": false,
      "type": "boolean",
      "value": "ON",
      "value_range": "ON|OFF"
    }
  ],
  "created": "2017-05-05T04:40:51+0800",
  "datastore_name": "mysql",
  "datastore_version_name": "5.6",
  "description": "Default parameter template for mysql 5.6",
  "id": "07fc12a8e0e94df7a3fcf53d0b5e1605pr01",
  "name": "default-mysql-5.6",
  "updated": "2017-05-05T04:40:51+0800"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

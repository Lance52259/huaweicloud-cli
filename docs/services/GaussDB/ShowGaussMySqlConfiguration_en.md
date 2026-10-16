# ShowGaussMySqlConfiguration

This API is used to obtain parameter details of a specified parameter template.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/configurations/{{configuration_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --configuration_id
    required    string    path    Parameter template ID.
```

## Examples

```bash
hcloud GaussDB ShowGaussMySqlConfiguration --cli-profile=profileName --project_id=value --configuration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configurations.id
    string    Parameter template ID.
  configurations.name
    string    Parameter template name.
  configurations.description
    string    Parameter template description.
  configurations.datastore.type
    string    DB engine. Currently, only **gaussdb-mysql** is supported.
  configurations.datastore.version
    string    DB engine version. To obtain the details about supported DB engine versions, call the API for querying the DB engine versions.
  configurations.created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
  configurations.updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset.
  parameter_values.{*}
    string    Mapping between parameter names and parameter values. You can specify parameter values based on the parameters in the default parameter template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": {
    "created": "2022-05-15T11:53:34+0000",
    "datastore": {
      "type": "gaussdb-mysql",
      "version": "8.0"
    },
    "description": "parameter1",
    "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
    "name": "myparameter",
    "updated": "2022-05-15T11:53:34+0000"
  },
  "parameter_values": {
    "binlog_gtid_simple_recovery": "ON",
    "binlog_rows_query_log_events": "OFF",
    "enforce_gtid_consistency": "ON",
    "gtid_mode": "ON",
    "innodb_online_alter_log_max_size": "134217728",
    "log-bin": "ON",
    "max_user_connections": "10",
    "mount_vip_when_failover": "ON"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

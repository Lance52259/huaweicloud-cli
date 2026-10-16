# ShowEntityConfiguration

This API is used to obtain information about parameters of a specified DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one.
  --entity_id
    required    string    query    - Instance ID, group ID, or node ID. You can call the API used for querying instances and details to obtain the value. If you do not have an instance, you can call the API used for creating an instance.
    - If the DB instance type is cluster and the shard or config parameter template is obtained, the value is the group ID. If the parameter template of the mongos node is obtained, the value is the node ID.
    - If the DB instance type is a replica set instance or a single node instance, the value is the instance ID.
```

## Examples

```bash
hcloud DDS ShowEntityConfiguration --cli-profile=profileName --project_id=value --instance_id=value --entity_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastore_version
    string    Database version.
  datastore_name
    string    Database type.
  created
    string    Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
  updated
    string    Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.
  parameters.[N].name
    string    The parameter name.
  parameters.[N].value
    string    Parameter value.
  parameters.[N].value_range
    string    The value range. For example, the value of the Integer type ranges from 0 to 1, and the value of the Boolean type is true or false.
  parameters.[N].restart_required
    boolean    Whether the instance needs to be restarted.
    - If the value is true, restart is required.
    - If the value is false, restart is not required.
  parameters.[N].readonly
    boolean    Whether the parameter group is read-only.
    - If the value false, the parameter is not read-only.
    - If the value is true, the parameter is read-only.
  parameters.[N].type
    string    The parameter type. The value can be integer, string, boolean, float, or list.
  parameters.[N].description
    string    The parameter description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configurations": {
    "created": "2017-01-01T10:00:00",
    "datastore_name": "mongos",
    "datastore_version": "4.0",
    "parameters": [
      {
        "description": "Specify the expiration time of idle cursors. DDS will delete idle cursors.\"",
        "name": "cursorTimeoutMillis",
        "readonly": false,
        "restart_required": false,
        "value": 600000,
        "value_range": "600000-1000000"
      }
    ],
    "updated": "2017-01-01T10:00:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# RestoreInstanceFromCollection

This API is used to restore databases and tables at a point in time.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/restore/collections`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Specifies the language.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --restore_collections.[N].database
    required    string    body    Specifies the database name.
  --restore_collections.[N].collections.[N].new_name
    optional    string    body    Specifies the table name after the restoration.
  --restore_collections.[N].collections.[N].old_name
    optional    string    body    Specifies the original table name before the restoration.
  --restore_collections.[N].collections.[N].restore_collection_time
    optional    string    body    Specifies the collection restoration time point.The value is a UNIX timestamp, in milliseconds. The time zone is UTC.
  --restore_collections.[N].restore_database_time
    optional    string    body    Specifies the database restoration time point. This parameter is mandatory for database-level restoration,The value is a UNIX timestamp, in milliseconds. The time zone is UTC.
```

## Examples

1. Run `hcloud DDS RestoreInstanceFromCollection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS RestoreInstanceFromCollection --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "restore_collections": [
      {
        "collections": [
          {
            "new_name": "value",
            "old_name": "value",
            "restore_collection_time": "value"
          }
        ],
        "database": "value",
        "restore_database_time": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS RestoreInstanceFromCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the asynchronous task for the restore operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "f85104b5-4a9c-4e0f-9505-fc5409d8f7ae"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

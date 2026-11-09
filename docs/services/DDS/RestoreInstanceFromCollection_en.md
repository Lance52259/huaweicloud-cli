# RestoreInstanceFromCollection

This API is used to restore databases and tables at a point in time.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/restore/collections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS RestoreInstanceFromCollection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS RestoreInstanceFromCollection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "restore_collections": [
      {
        "collections": [
          {
            "new_name": "string",
            "old_name": "string",
            "restore_collection_time": "string"
          }
        ],
        "database": "string",
        "restore_database_time": "string"
      }
    ]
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
hcloud DDS RestoreInstanceFromCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

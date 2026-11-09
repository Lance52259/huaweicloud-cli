# RestoreInstance

This API is used to restore data to the original DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/recovery`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Specifies the language.
  --source.instance_id
    required    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --target.instance_id
    required    string    body    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --source.backup_id
    optional    string    body    Specifies the ID of the backup to be restored. This parameter must be specified when the backup file is used for restoration.
  --source.restore_time
    optional    string    body    Specifies the time point of data restoration in the UNIX timestamp. The unit is millisecond and the time zone is UTC.
  --source.type
    optional    string    body    Specifies the restoration mode. Enumerated values include:
    - backup: indicates using backup files for restoration. In this mode, type is optional and backup_id is mandatory.
    - timestamp: indicates the point-in-time restoration mode. In this mode, type is mandatory and restore_time is mandatory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS RestoreInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS RestoreInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source": {
      "backup_id": "string",
      "instance_id": "string",
      "restore_time": "string",
      "type": "string"
    },
    "target": {
      "instance_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS RestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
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

# CreateGaussMySqlBackup

This API is used to create a manual backup.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    body    Instance ID, which is compliant with the UUID format.
  --name
    required    string    body    Backup name.
    
    The name must start with a letter and consist of 4 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), and underscores (_) are allowed.
  --description
    optional    string    body    Backup description. It contains up to 256 characters and cannot contain the following special characters: >!<"&'=
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CreateGaussMySqlBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CreateGaussMySqlBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "instance_id": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CreateGaussMySqlBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  backup.id
    string    Backup ID.
  backup.name
    string    Backup name.
  backup.description
    string    Backup description.
  backup.begin_time
    string    Backup start time in the "yyyy-mm-ddThh:mm:ssZ" format, where **T** indicates the start time of the time field, and **Z** indicates the time zone offset.
  backup.status
    string    Backup status. Value:
    - **BUILDING**: The backup is in progress. 
    - **COMPLETED**: The backup is complete. 
    - **FAILED**: The backup failed. 
    - **AVAILABLE**: The backup is available.
  backup.type
    string    Backup type. Value:
    - **manual**: manual full backup
  backup.instance_id
    string    Instance ID.
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "backup": {
    "begin_time": "2020-07-07T01:17:05+0800",
    "description": "Manual backup.",
    "id": "2f4ddb93-b901-4b08-93d8-1d2e472f30fe",
    "instance_id": "ef25188419f941309882d2986b2210b9in07",
    "name": "backup-1",
    "status": "BUILDING",
    "type": "manual"
  },
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateManualBackup

This API is used to create a manual backup.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    body    Instance ID
  --name
    required    string    body    Backup name. It must be 4 to 64 characters long, start with a letter, and contain only letters (case-sensitive), digits, hyphens (-), and underscores (_).
  --backup_database_individually
    optional    boolean    body    Backup databases individually or not. (Only Microsoft SQL Server and RDS for PostgreSQL supports partial backups.)
  --databases.[N].name
    optional    string    body    Database to be backed up for Microsoft SQL Server
  --description
    optional    string    body    Backup description. It contains a maximum of 256 characters and cannot contain the following special characters: >!<"&'=
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateManualBackup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateManualBackup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_database_individually": true,
    "databases": [
      {
        "name": "value"
      }
    ],
    "description": "value",
    "instance_id": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS CreateManualBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup": {
    "begin_time": "2016-09-12T01:17:05",
    "databases": [
      {
        "name": "db1"
      }
    ],
    "description": "This is a description",
    "id": "2f4ddb93-b901-4b08-93d8-1d2e472f30fe",
    "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin04",
    "name": "backupDemo",
    "status": "BUILDING",
    "type": "manual"
  }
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

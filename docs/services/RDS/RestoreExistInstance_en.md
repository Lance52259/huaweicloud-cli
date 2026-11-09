# RestoreExistInstance

This API is used to restoring data to an existing DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3.1/{{project_id}}/instances/recovery`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --source.instance_id
    required    string    body    Instance ID
  --target.instance_id
    required    string    body    ID of the target instance
  --source.backup_id
    optional    string    body    ID of the backup to be restored. This parameter must be specified when the backup file is used for restoration.
  --source.database_name.{*}
    optional    string    body    This parameter applies only to the Microsoft SQL Server DB engine. If this parameter is specified, you can restore all or specific databases and rename new databases. If this parameter is not specified, all databases are restored by default.
     
     - New database names must be different from the database names on the original and target DB instances. If they are left blank, the original database names will be used for restoration by default.
     
     - New database names cannot contain the following fields (case-insensitive): rdsadmin, master, msdb, tempdb, model, and resource.
     
     - Each database name can consist of 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --source.restore_all_database
    optional    boolean    body    Whether to restore all databases. This field is supported only for the Microsoft SQL Server DB engine. The default value is **false**, indicating that not all databases are to be restored to the target instance.
     - Notice:
     If you want to restore all databases to an existing instance, set **restore_all_database** to **true**.
  --source.restore_time
    optional    integer    body    Time point of data restoration in the UNIX timestamp format. The unit is millisecond and the time zone is UTC.
  --source.type
    optional    string    body    Restoration mode. Enumerated values include:
     
     - **backup**: indicates using backup files for restoration. In this mode, **type** is optional and **backup_id** is mandatory.
     - **timestamp**: indicates the point-in-time restoration mode. In this mode, **type** is mandatory and **restore_time** is mandatory.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS RestoreExistInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS RestoreExistInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "source": {
      "backup_id": "value",
      "database_name": {
        "{*}": {
          "oldDbName": "newDbName"
        }
      },
      "instance_id": "value",
      "restore_all_database": true,
      "restore_time": 1,
      "type": "value"
    },
    "target": {
      "instance_id": "value"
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
hcloud RDS RestoreExistInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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

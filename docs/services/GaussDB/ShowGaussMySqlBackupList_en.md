# ShowGaussMySqlBackupList

This API is used to query full backups.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --backup_id
    optional    string    query    Backup ID.
  --backup_type
    optional    string    query    Backup type.
    
    Value:
    - **auto**: automated full backup
    - **manual**: manual full backup
  --begin_time
    optional    string    query    Query start time. The format is "yyyy-mm-ddThh:mm:ssZ". 
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --end_time
    optional    string    query    Query end time. The format is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. 
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --instance_id
    optional    string    query    Instance ID.
  --instance_name
    optional    string    query    Instance name.
  --limit
    optional    string    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --name
    optional    string    query    Backup name.
  --offset
    optional    string    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlBackupList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlBackupList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "backup_id": "value",
    "backup_type": "value",
    "begin_time": "value",
    "end_time": "value",
    "instance_id": "value",
    "instance_name": "value",
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlBackupList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].id
    string    Backup ID.
  backups.[N].name
    string    Backup name.
  backups.[N].begin_time
    string    Backup start time in the "yyyy-mm-ddThh:mm:ssZ" format. 
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  backups.[N].end_time
    string    Backup end time in the "yyyy-mm-ddThh:mm:ssZ" format. 
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  backups.[N].status
    string    Backup status. Value:
    - **BUILDING**: The backup is in progress. 
    - **COMPLETED**: The backup is complete. 
    - **FAILED**: The backup failed. 
    - **AVAILABLE**: The backup is available.
  backups.[N].take_up_time
    integer    Backup duration, in minutes.
  backups.[N].type
    string    Backup type. Value:
    - auto: automated full backup. 
    - manual: manual full backup
  backups.[N].size
    number    Backup size in MB.
  backups.[N].datastore.type
    string    DB engine. Currently, only **gaussdb-mysql** is supported.
  backups.[N].datastore.version
    string    Database version.
    
    To obtain the supported database version, see the **name** field returned in [Querying Version Information About a DB Engine] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlEngineVersion.html).
  backups.[N].instance_id
    string    Instance ID.
  backups.[N].instance_name
    string    Instance name.
  backups.[N].backup_level
    string    Backup level. This parameter is returned when level-1 backup is enabled.
  backups.[N].description
    string    Description of the backup file.
  backups.[N].backup_mode
    string    **Definition**：
    Backup Type。
    **Range**：
    - differential.
    - completed.
  total_count
    integer    Number of backup files.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "backup_level": "2",
      "begin_time": "2020-07-08T18:41:14+0800",
      "datastore": {
        "type": "gaussdb-mysql",
        "version": "8.0"
      },
      "end_time": "2020-07-08T20:45:14+0800",
      "id": "7420f28010084e838113e78f77093093br07",
      "instance_id": "3ef58db3986540d19f95151309368d34in07",
      "instance_name": "GaussDBforMySQL-gauss-e747",
      "name": "GaussDBforMySQL-gauss-e747-20200708185048266",
      "size": 2803,
      "status": "COMPLETED",
      "take_up_time": 2,
      "type": "auto"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

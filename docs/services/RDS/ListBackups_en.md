# ListBackups

This API is used to obtain details about backups.

- Service: RDS (RDS)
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
    optional    string    header    Language
  --instance_id
    required    string    query    Instance ID
  --backup_id
    optional    string    query    Backup ID
  --backup_type
    optional    string    query    Backup type. Value:
     
     - **auto**: automated full backup
     - **manual**: manual full backup
     - **fragment**: differential full backup
     - **incremental**: automated incremental backup
  --begin_time
    optional    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. This parameter must be used together with **end_time**.
  --end_time
    optional    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format. The end time must be later than the start time. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. This parameter must be used together with **begin_time**.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value cannot be a negative number. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --status
    optional    string    query    Backup status. Only the full backup statuses of RDS for SQL Server instances can be filtered. Value:
    
    - **BUILDING**: Backup in progress
    - **COMPLETED**: Backup completed
    - **FAILED**: Backup failed
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListBackups --skeleton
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
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "associated_with_ddm": false,
      "begin_time": "2018-08-06T12:41:14+0800",
      "databases": [
        {
          "name": "user01"
        },
        {
          "name": "user02"
        }
      ],
      "datastore": {
        "type": "SQLServer",
        "version": "2014_WEB"
      },
      "end_time": "2018-08-06T12:43:14+0800",
      "id ": "43e4feaab48f11e89039fa163ebaa7e4br04",
      "instance_id": "a48e43ff268f4c0e879652d65e63d0fbin04",
      "name": "xxxx.xxx",
      "size": 2803,
      "status": "COMPLETED",
      "type": "manual"
    }
  ],
  "total_count": 1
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

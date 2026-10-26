# ShowGaussMySqlIncrementalBackupList

This API is used to query incremental backups.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/incremental-backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --begin_time
    optional    string    query    Query start time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    When **begin_time** is not empty, **end_time** is mandatory.
  --display_offsite_backup
    optional    boolean    query    **Definition**
    
    Whether to display cross-region incremental backups.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **true**: Both same-region and cross-region incremental backups are displayed.
    - **false**: Only same-region incremental backups are displayed.
    
    **Default Value**
    
    false
  --end_time
    optional    string    query    Query end time. The format is yyyy-mm-ddThh:mm:ssZ and the end time must be later than the start time.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
    
    When **end_time** is not empty, **begin_time** is mandatory.
  --limit
    optional    string    query    Number of records returned by a query. Value: **10** (default value), **20**, or ** 50**
  --offset
    optional    string    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlIncrementalBackupList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlIncrementalBackupList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "begin_time": "value",
    "display_offsite_backup": true,
    "end_time": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlIncrementalBackupList --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Backup start time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  backups.[N].end_time
    string    Backup end time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  backups.[N].size
    number    Backup size, in KB.
  backups.[N].backup_type
    string    **Definition**
    
    Incremental backup type.
    
    **Range**
    
    - **Log**: same-region incremental backups
    - **OffSiteLog**: cross-region incremental backups
  backups.[N].instance_id
    string    Instance ID.
  total_count
    integer    Total number of backups.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backups": [
    {
      "begin_time": "2022-07-07T12:41:14+0800",
      "end_time": "2022-07-08T12:45:14+0800",
      "id": "f0d2aea28d26t4848b8c84ed3fea1822fbr07",
      "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
      "name": "GaussDBforMySQL--20230728181555006",
      "size": 0.109375
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

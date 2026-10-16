# ListBackups

This API is used to obtain details about backups.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --backup_id
    optional    string    query    Backup ID.
  --backup_type
    optional    string    query    Backup type. Value:
    **auto**: automated full backup.
    **manual**: manual full backup.
  --begin_time
    optional    string    query    Query start time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. This parameter must be used together with **end_time**.
  --end_time
    optional    string    query    Query end time. The format is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**. This parameter must be used together with **begin_time**.
  --instance_id
    optional    string    query    Instance ID.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListBackups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListBackups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListBackups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].id
    string    Backup ID.
  backups.[N].name
    string    Backup name.
  backups.[N].description
    string    Description of the backup file.
  backups.[N].begin_time
    string    Backup start time in the "yyyy-mm-ddThh:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  backups.[N].end_time
    string    Backup end time in the "yyyy-mm-ddThh:mm:ssZ" format.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  backups.[N].status
    string    Backup status.
  backups.[N].size
    number    Backup size in MB.
  backups.[N].type
    string    Backup type.
  backups.[N].datastore.type
    string    DB engine. The value is case-insensitive and can be any of the following:
    
    GaussDB(for openGauss)
  backups.[N].datastore.version
    string    DB engine version. If this parameter is not specified, the latest version is used by default.
  backups.[N].instance_id
    string    Instance ID.
  total_count
    integer    Number of backup files.
```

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
        "type": "GaussDB(for openGauss)",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

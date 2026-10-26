# ListBackupsDetails

This API is used to obtain backups of an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.2/{{project_id}}/backups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --backup_id
    optional    string    query    **Definition**:
    Backup ID, which uniquely identifies an instance backup and is used to query information about a backup. When you call this API for the first time and only specify the mandatory parameter project_id, you can obtain the value of backup_id from the response parameters.
    **Constraints**:
    N/A
    **Range**:
    The value is compliant with the UUID format and can contain 36 characters. Only letters and digits are allowed.
    **Default Value**:
    N/A
  --backup_type
    optional    string    query    **Definition**:
    Backup type.
    **Constraints**:
    N/A
    **Range**:
    auto: instance-level automated full backup  manual: instance-level manual full backup
    **Default Value**:
    N/A
  --begin_time
    optional    string    query    **Definition**:
    Query start time in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800. Example: 2022-05-09T16:01:10+0800.
    **Constraints**:
    This parameter can be used together with end_time. If end_time is not used, the backups created after begin_time are returned. If end_time is used, the backups created between begin_time and end_time are returned.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time
    optional    string    query    **Definition**:
    Query end time. The format is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800. Example: 2022-05-09T16:01:10+0800.
    **Constraints**:
    This parameter can be used together with begin_time. If begin_time is not used, the backups created before end_time are returned. If begin_time is used, the backups created between begin_time and end_time are returned.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    [0,100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    [0,10^10-1]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListBackupsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListBackupsDetails --skeleton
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
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListBackupsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backups.[N].id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].description
    string    **Definition**:
    Enterprise project description.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].begin_time
    string    **Definition**:
    Backup start time in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].end_time
    string    **Definition**:
    Log end time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].status
    string    **Definition**:
    Instance status.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.
    **Default Value**:
    N/A
  backups.[N].size
    number    **Definition**:
    Storage space, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].type
    string    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  backups.[N].datastore.type
    string    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  backups.[N].datastore.version
    string    **Definition**:
    Service engine version, for example, 8.210.0.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  backups.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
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
        "type": "GaussDB",
        "version": "V2.0-1.4"
      },
      "end_time": "2018-08-06T12:43:14+0800",
      "id ": "43e4feaab48f11e89039fa163ebaa7e4br14",
      "instance_id": "a48e43ff268f4c0e879652d65e63d0fbin14",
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

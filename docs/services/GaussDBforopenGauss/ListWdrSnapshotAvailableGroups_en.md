# ListWdrSnapshotAvailableGroups

This API is used to query the list of available WDR snapshot groups of an instance, excluding the snapshots whose kernel has been reset (node restart, primary/standby switchover, RESET operation on performance metrics, or DROP DATABASE).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots/available-groups`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --begin_time
    required    string    query    **Definition**:
    Query start time in the yyyy-mm-ddThh:mm:ssZ format. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800. Example: 2022-05-09T16:01:10+0800.
    **Constraints**:
    This parameter can be used together with end_time. If end_time is not used, the backups created after begin_time are returned. If end_time is used, the backups created between begin_time and end_time are returned.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --end_time
    required    string    query    **Definition**:
    Query end time. The format is "yyyy-mm-ddThh:mm:ssZ" and the end time must be later than the start time. T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800. Example: 2022-05-09T16:01:10+0800.
    **Constraints**:
    This parameter can be used together with begin_time. If begin_time is not used, the backups created before end_time are returned. If begin_time is used, the backups created between begin_time and end_time are returned.
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --skeleton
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
    "end_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotAvailableGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  groups.[N].total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  groups.[N].begin_time
    integer    **Definition**:
    Backup start time in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between calendar and hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the offset is +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  groups.[N].end_time
    integer    **Definition**:
    Log end time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  groups.[N].snapshots.[N].id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  groups.[N].snapshots.[N].start_time
    integer    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.    The HH value must be 1 greater than the hh value.  The values of mm and MM must be the same and must be set to 00.   Example value:    08:00-09:00  23:00-00:00   If backup_strategy in the request body is left blank, 02:00-03:00 is returned for start_time by default.
    **Default Value**:
    N/A
  groups.[N].snapshots.[N].end_time
    integer    **Definition**:
    Log end time.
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
  "groups": [
    {
      "begin_time": 1735704123000,
      "end_time": 1735709403000,
      "snapshots": [
        {
          "end_time": 1735704603000,
          "id": "1",
          "start_time": 1735704123000
        },
        {
          "end_time": 1735709403000,
          "id": "2",
          "start_time": 1735708203000
        }
      ],
      "total_count": 2
    },
    {
      "begin_time": 1735713003000,
      "end_time": 1735718103000,
      "snapshots": [
        {
          "end_time": 1735713183000,
          "id": "3",
          "start_time": 1735713003000
        },
        {
          "end_time": 1735717203000,
          "id": "4",
          "start_time": 1735716783000
        },
        {
          "end_time": 1735718103000,
          "id": "5",
          "start_time": 1735717803000
        }
      ],
      "total_count": 3
    }
  ],
  "total_coutn": 2
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.00114000",
  "error_msg": "Example"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListInstanceErrorLogs

This API is used to query the link for downloading error logs.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/error-log`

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
  --end_time
    required    string    query    **Definition**:
    End time in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**:
    Only error logs generated in the past 30 days can be queried.  The value of end_time must be later than that of start_time.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start_time
    required    string    query    **Definition**:
    Start time in the yyyy-mm-ddThh:mm:ssZ format.  T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    N/A
    **Range**:
    1–100
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 0 and limit is set to 10, only the 1st to 10th records are displayed.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    Non-negative number
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListInstanceErrorLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListInstanceErrorLogs --skeleton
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
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListInstanceErrorLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**:
    Total number of error logs.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  log_files.[N].status
    string    **Definition**:
    Log collection status.
    **Constraints**:
    N/A
    **Range**:
    ENABLE: Preparation completed.  DISABLE: Preparation failed.
    **Default Value**:
    N/A
  log_files.[N].file_name
    string    **Definition**:
    Log file name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  log_files.[N].start_time
    string    **Definition**:
    Log start time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  log_files.[N].end_time
    string    **Definition**:
    Log end time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  log_files.[N].file_size
    string    **Definition**:
    Log file size in KB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  log_files.[N].file_link
    string    **Definition**:
    Link for downloading the log file.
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
  "log_files": [
    {
      "end_time": "1651823943244",
      "file_link": "***",
      "file_name": "d289e7f024d741698fb94d73316874ffin14_collector_20220506_155941.tar.gz",
      "file_size": "62",
      "start_time": "1651820343244",
      "status": "ENABLE"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

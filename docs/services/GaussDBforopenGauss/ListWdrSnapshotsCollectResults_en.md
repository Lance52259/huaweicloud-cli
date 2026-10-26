# ListWdrSnapshotsCollectResults

This API is used to query collection results for WDR snapshots reports.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/wdr-snapshots`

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
    optional    string    query    Query end time. The format is "yyyy-mm-ddThh:mm:ssZ". Here, T indicates the start of a certain time; Z represents the time zone offset, for example, Beijing time is displayed as +0800.
  --job_end_time
    optional    string    query    **Definition**:
    End time of the time range for creating a collection task. You can query the results of the tasks whose creation time is earlier than or equal to the end time. The format is yyyy-mm-ddThh:mm:ssZ. T indicates the start time of a time range, and Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded as %2B, and the minus sign (-) in the time zone does not need to be encoded. For example, if the time zone offset is +0800, the job_end_time parameter is encoded as job_end_time=2024-03-16T17:20:33%2B0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --job_id
    optional    string    query    Collection task ID. Enter the value of the job_id field returned by the WDR snapshot collection interface to filter and query the result details of the corresponding collection task.
  --job_start_time
    optional    string    query    **Definition**:
    Start time of the collection task. You can query the task results whose creation time is later than or equal to the start time. The format is yyyy-mm-ddThh:mm:ssZ. T indicates the start time, and Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded as %2B, and the minus sign (-) in the time zone does not need to be encoded. For example, if the time zone offset is +0800, the parameter value is job_start_time=2024-03-15T17:20:33%2B0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    Number of query records. Default is 10, cannot be a negative number, minimum value is 1, and maximum value is 100.
  --offset
    optional    integer    query    Index position, offset. Queries start after skipping offset records from the first data record. The default value is 0 (indicating that the query starts from the first data record). This value must be a number and cannot be negative.
  --start_time
    optional    string    query    Query start time. The format is "yyyy-mm-ddThh:mm:ssZ". Here, T indicates the beginning of a certain time; Z represents the time zone offset, for example, Beijing time is displayed as +0800.
  --status
    optional    string    query    **Definition**:
    Collection status of a task. After entering the status, you can query the task result of the corresponding collection status. 
    **Constraints**:
    Fuzzy match is not supported, and the value is case-sensitive. Enter a complete and valid status value.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --wdr_type
    optional    string    query    **Definition**:
    After entering the information, you can query the task result of the corresponding collection type.
    **Constraints**:
    Fuzzy match is not supported. The value is case-sensitive and must be a complete valid enumerated value.
    **Range**:
    - cluster: instance level. 
    - component: component level. 
    - pdb: tenant level.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --skeleton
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
    "job_end_time": "value",
    "job_id": "value",
    "job_start_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "status": "value",
    "wdr_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListWdrSnapshotsCollectResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**：
    Total number of records.
    **Range**：
    N/A
  wdr_snapshots.[N].job_id
    string    **Definition**：
    Job ID.
    **Range**：
    N/A
  wdr_snapshots.[N].wdr_type
    string    **Definition**：
    Collection type.
    **Range**：
    - At the instance level, it is called a cluster.
    - At the component level, it is called a component.
  wdr_snapshots.[N].file_size
    integer    **Definition**：
    The file size unit is KB. This value is not empty when status is SUCCESS.
    **Range**：
    N/A
  wdr_snapshots.[N].start_time
    string    **Definition**：
    The start snapshot time entered when issuing the collection. The format is "yyyy-mm-ddThh:mm:ssZ". Here, T indicates the beginning of a certain time; Z represents the time zone offset, for example, Beijing time is displayed as +0800.
    **Range**：
    N/A
  wdr_snapshots.[N].end_time
    string    **Definition**：
    The end snapshot time entered when issuing the collection. The format is "yyyy-mm-ddThh:mm:ssZ". Here, T indicates the start of a certain time; Z represents the time zone offset, for example, Beijing time is displayed as +0800.
    **Range**：
    N/A
  wdr_snapshots.[N].download_url
    string    **Definition**：
    Report download link, valid for 30 minutes. This value is not empty when the status is SUCCESS.
    **Range**：
    N/A
  wdr_snapshots.[N].status
    string    **Definition**:
      Collection status.
    **Range**:
      - SUCCESS: Collection successful.
      - FAILED: Collection failed.
      - EXPORTING: Collecting.
  wdr_snapshots.[N].notes
    string    **Definition**：
    Note: When the collection type is component-level, the content includes the collected Component ID.
    **Range**：
    N/A
  wdr_snapshots.[N].job_create_time
    string    **Definition**：
    Time when a WDR generation job was created. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The current time is always in the +0 time zone. For example, 2025-07-08T10:57:59+0000.
    **Range**：
    N/A
  wdr_snapshots.[N].start_snapshot_id
    string    **Definition**：
    ID of the first comparison snapshot used to generate a WDR, for example, 20024. This parameter is only valid for the collection job whose report generation mode is snapshot_id. This parameter is left blank if the report generation mode is time_range.
    **Range**：
    N/A
  wdr_snapshots.[N].end_snapshot_id
    string    **Definition**：
    ID of the second comparison snapshot used to generate a WDR, for example, 20025. This parameter is only valid for the collection job whose report generation mode is snapshot_id. This parameter is left blank if the report generation mode is time_range.
    **Range**：
    N/A
  wdr_snapshots.[N].file_name
    string    **Definition**：
    Name of a temporary WDR file.
    **Range**：
    N/A
  wdr_snapshots.[N].file_path
    string    **Definition**：
    Path for storing a temporary WDR file.
    **Range**：
    N/A
  wdr_snapshots.[N].obs_bucket.name
    string    **Definition**：
    OBS bucket name.
    **Range**：
    N/A
  wdr_snapshots.[N].obs_bucket.type
    string    **Definition**：
    OBS bucket type.
    **Range**：
    - common： public bucket
    - aps：dedicated bucket for intelligent O&M
  wdr_snapshots.[N].obs_bucket.url
    string    **Definition**：
    URL for accessing OBS
    **Range**：
    N/A
  wdr_snapshots.[N].obs_bucket.port
    integer    **Definition**：
    OBS service port.
    **Range**：
    N/A
  wdr_snapshots.[N].obs_bucket.domain_id
    string    **Definition**：
    End tenant ID.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1,
  "wdr_snapshots": [
    {
      "download_url": "https://obs.cn-xianhz-1.myhuaweicloud.com:443/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/3db8d2ef74fc43c690846615e3a2561ain14_654a9dc85c8c4b7f9a03d4e800ff4731no14_force_switch_log1671865548916?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1672038145\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=OjNtzxHcR9WqTFlcHByNU1KL7y8%3D",
      "end_time": "2024-02-27T04:31:40+0000",
      "file_size": 1024,
      "job_id": "56c196275a9a59f6c4c047414d64a5a7",
      "notes": "dn_6001,dn_6002",
      "start_time": "2024-02-23T08:31:16+0000",
      "status": "SUCCESS",
      "wdr_type": "component"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListAspInfos

This API is used to query ASP collection results.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/asp`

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
    optional    string    query    **Definition**:
    Query end time. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-16T17:20:33+0800) of end_time needs to be encoded as 2024-03-16T17:20:33%2B0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --job_id
    optional    string    query    **Definition**:
    Collection job ID.
    It is the job ID returned by the ASP collection interface and can be used to filter and query the results of the corresponding collection job.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    [1,100]
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    N/A
    **Range**:
    [0,2^31-1]
    **Default Value**:
    0: The query starts from the first data record.
  --start_time
    optional    string    query    **Definition**:
    Query start time. The format is yyyy-mm-ddThh:mm:ssZ. T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. The plus sign (+) in the time zone must be URL-encoded to %2B, and the minus sign (-) in the time zone does not need to be encoded.
    For example, in the Beijing time zone, the time zone offset is shown as +0800 and the value (2024-03-16T17:20:33+0800) of start_time needs to be encoded as 2024-03-16T17:20:33%2B0800.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListAspInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListAspInfos --skeleton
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
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListAspInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  asp.[N].job_id
    string    **Definition**:
    Job ID.
    **Range**:
    N/A
  asp.[N].file_size
    integer    **Definition**:
    File size, in KB.
    **Range**:
    When the value of status is SUCCESS, the value of this parameter cannot be left blank.
  asp.[N].start_time
    string    **Definition**:
    Collection start time.
    The format is yyyy-mm-ddThh:mm:ssZ.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Range**:
    N/A
  asp.[N].end_time
    string    **Definition**:
    Collection end time.
    The format is yyyy-mm-ddThh:mm:ssZ.
    T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as +0800.
    **Range**:
    N/A
  asp.[N].download_url
    string    **Definition**:
    Link for downloading reports. The validity period is 30 minutes.
    **Range**:
    When the value of status is SUCCESS, the value of this parameter cannot be left blank.
  asp.[N].status
    string    **Definition**:
    Collection status.
    **Range**:
    - SUCCESS：Reports are collected.
    - FAILED：Reports fail to be collected.
    - EXPORTING：Reports are being collected.
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "asp": [
    {
      "download_url": "https://obs.cn-xianhz-1.myhuaweicloud.com:443/dbsbucket.cn.xianhz.1.078ed4a64e00d4ae0fabc00f65551980/3db8d2ef74fc43c690846615e3a2561ain14_654a9dc85c8c4b7f9a03d4e800ff4731no14_force_switch_log1671865548916?AWSAccessKeyId=SPDYAHNWGSHIDCNRI7UJ\u0026Expires=1672038145\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=OjNtzxHcR9WqTFlcHByNU1KL7y8%3D",
      "end_time": "2023-08-01T15:32:11+0000",
      "file_size": 1024,
      "job_id": "56c196275a9a59f6c4c047414d64a5a7",
      "start_time": "2023-07-24T18:38:10+0000",
      "status": "SUCCESS"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

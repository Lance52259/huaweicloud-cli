# ListDdlLogs

This API is used to query the DDL logs that can be downloaded of a specified instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ddl-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID of a tenant in a project.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --node_id
    required    string    query    **Definition**
    
    Node ID within an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --end_time
    optional    integer    query    **Definition**
    
    End time. 
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --limit
    optional    integer    query    **Definition**
    
    Number of records displayed on each page.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1-100
    
    **Default Value**
    
    10
  --offset
    optional    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be a non-negative integer.
    
    **Range**
    
    ≥0
    
    **Default Value**
    
    0
  --start_time
    optional    integer    query    **Definition**
    
    Start time. 
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListDdlLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListDdlLogs --skeleton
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
    "end_time": 1,
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListDdlLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ddl_logs.[N].id
    string    **Definition**
    
    Log file ID.
    
    **Range**
    
    N/A
  ddl_logs.[N].file_name
    string    **Definition**
    
    Log file name.
    
    **Range**
    
    N/A
  ddl_logs.[N].file_size
    integer    **Definition**
    
    Log file size, in bytes.
    
    **Range**
    
    N/A
  ddl_logs.[N].create_time
    string    **Definition**
    
    Creation time for log file upload.
    
    **Range**
    
    N/A
  ddl_logs.[N].end_time
    string    **Definition**
    
    End time for log file upload.
    
    **Range**
    
    N/A
  ddl_logs.[N].status
    string    **Definition**
    
    Log file status.
    
    **Range**
    
    - **Active**: normal
    - **Disable**: unavailable
  total_count
    integer    **Definition**
    
    Total number of records.
    
    **Range**
    
    N/A
  keep_days
    integer    **Definition**
    
    Log retention days.
    
    **Range**
    
    N/A
  switch_status
    string    **Definition**
    
    Whether DDL log download is enabled.
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "download_files": [
    {
      "create_time": "2026-03-25 12:00:00",
      "end_time": "2026-03-25 13:00:00",
      "file_name": "20260325190036_OmaLog",
      "file_size": 1024000,
      "id": "a193e8a9f1cdt49d886153ced55b5b661br07",
      "stauts": "Active"
    },
    {
      "create_time": "2026-03-25 06:59:34",
      "end_time": "2026-03-25 07:59:29",
      "file_name": "20260325150000_OmaLog",
      "file_size": 1844832,
      "id": "3f18b461f8a8t4a4539b2a76151bbb0b0br07",
      "stauts": "Active"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListAuditLogs

This API is used to obtain audit logs.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/audit-logs`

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
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --end_time
    required    string    query    **Definition**
    
    Query end time.
    
    **Constraints**
    The format is yyyy-mm-ddThh:mm:ssZ. The end time must be later than the start time and the time span cannot be longer than 30 days.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --limit
    required    integer    query    **Definition**
    
    Number of records to be queried.
    
    **Constraints**
    
    The value must be an integer and cannot be a negative number.
    
    **Range**
    
    1–100
    
    **Default Value**
    
    10
  --offset
    required    integer    query    **Definition**
    
    Index offset. The query starts from the next piece of data indexed by this parameter.
    
    **Constraints**
    
    The value must be an integer and cannot be a negative number.
    
    **Range**
    
    ≥ 0
    
    **Default Value**
    
    0
  --start_time
    required    string    query    **Definition**
    
    Query start time.
    
    **Constraints**
    
    The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListAuditLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListAuditLogs --skeleton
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
hcloud GaussDB ListAuditLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  audit_logs.[N].id
    string    **Definition**
    
    Audit log ID.
    
    **Range**
    
    N/A
  audit_logs.[N].name
    string    **Definition**
    
    Audit log file name.
    
    **Range**
    
    N/A
  audit_logs.[N].size
    integer    **Definition**
    
    Audit log size, in KB.
    
    **Range**
    
    N/A
  audit_logs.[N].begin_time
    string    **Definition**
    
    Start time of the audit log. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
    
    **Range**
    
    N/A
  audit_logs.[N].end_time
    string    **Definition**
    
    End time of the audit log. The format is yyyy-mm-ddThh:mm:ssZ.
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
    
    **Range**
    
    N/A
  total_count
    integer    **Definition**
    
    Total number of records.
    
    **Range**
    
    ≥ 0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_logs": [
    {
      "begin_time": "2019-11-06T09:03:34+0800",
      "end_time": "2019-11-06T10:39:15+0800",
      "id": "fa163ea0e2bet11e9d832166a2cf894c5br01",
      "name": "317156_20190916032844_eb8fe5d181ec44a2850302691541f760in01_Audit_166a2cf8-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    },
    {
      "begin_time": "2019-11-07T09:04:35+0800",
      "end_time": "2019-11-07T10:38:16+0800",
      "id": "fa163ea0e2bet11e9d832136a668094c5br01",
      "name": "317162_20190916032838_eb8fe5d181ec44a2850302691541f760in01_Audit_136a6680-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

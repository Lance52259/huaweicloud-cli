# ListHistoryWaitEvents

Query history wait events.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/history-wait-event`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    **Parameter Explanation**:
    
    End time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --start_time
    required    integer    query    **Parameter Explanation**:
    
    Start time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --limit
    optional    integer    query    **Description**:
    
    Number of records to query. Default is 100, cannot be negative, minimum value is 1, maximum value is 1000.
    
    **Limitations**:
    None.
    **Range**:
    minimum value is 1, maximum value is 1000.
    
    **Default Value**:
    
    100
  --offset
    optional    integer    query    **Description**:
    
    Index position, offset. Start querying from the data after offset records, default is 0 (offset 0 means start from the first record), must be a number, cannot be negative.
    
    **Limitations**:
    
    The value must be a non-negative number.
    
    **Range**:
    
    Integer greater than or equal to 0
    
    **Default Value**:
    
    0
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListHistoryWaitEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListHistoryWaitEvents --skeleton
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
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListHistoryWaitEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "events": [
    {
      "count": 1,
      "sample_time": "2025-12-02 18:03:27",
      "session_status": "",
      "wait_event_name": "",
      "wait_event_type": ""
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

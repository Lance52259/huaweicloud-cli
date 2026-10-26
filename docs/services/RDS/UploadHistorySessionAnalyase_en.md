# UploadHistorySessionAnalyase

Upload history session analysis

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/history-session-analyse-upload`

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
    required    integer    body    **Parameter Explanation**:
    
    End time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --start_time
    required    integer    body    **Parameter Explanation**:
    
    Start time in the UTC timestamp format
    
    **Value Range**:
    
    Not applicable.
    
    **Default Value**:
    
    Not applicable.
  --type
    required    string    body    type.
    session    Indicates the download history session.
    wait_event    Indicates the download history wait events.
    top_sql    Indicates the top SQL in download history.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UploadHistorySessionAnalyase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UploadHistorySessionAnalyase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": 1,
    "start_time": 1,
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS UploadHistorySessionAnalyase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3f1affd1-f05f-48c5-84e5-642d2b2c7285"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

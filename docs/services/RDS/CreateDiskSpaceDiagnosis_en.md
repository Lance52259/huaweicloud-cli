# CreateDiskSpaceDiagnosis

Disk space capacity trend diagnosis

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/diagnosis/disk`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID, which is the unique identifier of an instance.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --end_time
    required    string    body    **Description**：
    
    End date, in the format yyy-mm-ddThh:mm:ssZ. T indicates the start of a time; Z indicates the time zone offset, for example, the Beijing time offset is displayed as +0800.
    
    **Limitations**：
    
    The start date range must be within 24 hours.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --start_time
    required    string    body    **Description**：
    
    Start date, in the format yyy-mm-ddThh:mm:ssZ. T indicates the start of a time; Z indicates the time zone offset, for example, the Beijing time offset is displayed as +0800.
    
    **Limitations**：
    
    The start date range must be within 24 hours.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS CreateDiskSpaceDiagnosis --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS CreateDiskSpaceDiagnosis --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "start_time": "value"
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
hcloud RDS CreateDiskSpaceDiagnosis --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 202)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

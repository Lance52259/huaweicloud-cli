# ShowRealtimeSessionTaskStatus

This API is used to check the status of the task for collecting all real-time session information of an instance up to the current time.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/realtime-session-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowMysqlInstanceList.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --node_id
    required    string    path    **Definition**
    
    Node ID.
    To obtain this value, see [Querying Details of a DB Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlInstanceInfoUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters, starting with a UUID and ending with **no07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --request_id
    required    string    query    **Definition**
    
    ID of the task for collecting all real-time session information.
    
    To obtain this value, see [Collecting All Real-Time Session Information](https://support.huaweicloud.com/intl/en-us/api-taurusdb/CollectRealtimeSession.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. Run `hcloud GaussDB ShowRealtimeSessionTaskStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowRealtimeSessionTaskStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "node_id": "value",
    "project_id": "value"
  },
  "query": {
    "request_id": "value"
  }
}
```

```bash
hcloud GaussDB ShowRealtimeSessionTaskStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    
    Status of the task for collecting all real-time session information.
    
    **Range**
    
    - **running**: The task is running.
    - **finished**: The task is complete.
    - **error**: An error occurs.
    - **unrecognized**: The status is not recognized.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"status\": \"finished\"\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

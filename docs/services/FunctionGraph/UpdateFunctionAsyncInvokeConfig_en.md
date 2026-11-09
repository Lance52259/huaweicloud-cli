# UpdateFunctionAsyncInvokeConfig

This API is used to configure asynchronous execution notification for a function.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/async-invoke-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --destination_config.on_failure.destination
    optional    string    body    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  --destination_config.on_failure.param
    optional    string    body    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  --destination_config.on_success.destination
    optional    string    body    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  --destination_config.on_success.param
    optional    string    body    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  --enable_async_status_log
    optional    boolean    body    Whether to enable asynchronous invocation status persistence.
  --log_group_id
    optional    string    body    Log group ID.
  --log_group_name
    optional    string    body    Log group name.
  --log_stream_id
    optional    string    body    Log stream ID.
  --log_stream_name
    optional    string    body    Log stream name.
  --max_async_event_age_in_seconds
    optional    integer    body    Maximum validity period of a message. Value range: 1s to 86,400s. Default value: 3600s.
  --max_async_retry_attempts
    optional    integer    body    Maximum number of retry attempts to be made if asynchronous invocation fails. Default value: 1. Value range: 0–3.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "destination_config": {
      "on_failure": {
        "destination": "OBS",
        "param": "{\"bucket\":\"fgs-invoke\",\"prefix\":\"/function1/\",\"expires\":1}"
      },
      "on_success": {
        "destination": "OBS",
        "param": "{\"bucket\":\"fgs-invoke\",\"prefix\":\"/function1/\",\"expires\":1}"
      }
    },
    "enable_async_status_log": false,
    "log_group_id": "string",
    "log_group_name": "string",
    "log_stream_id": "string",
    "log_stream_name": "string",
    "max_async_event_age_in_seconds": 60,
    "max_async_retry_attempts": 3
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph UpdateFunctionAsyncInvokeConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  func_urn
    string    Function URN.
  max_async_event_age_in_seconds
    integer    Maximum validity period of a message. Value range: 60–86,400. Unit: second.
  max_async_retry_attempts
    integer    Maximum number of retry attempts to be made if asynchronous invocation fails. Default value: 3. Value range: 0–8.
  destination_config.on_success.destination
    string    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  destination_config.on_success.param
    string    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  destination_config.on_failure.destination
    string    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  destination_config.on_failure.param
    string    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  created_time
    string    Time when asynchronous execution notification was configured.
  last_modified
    string    Time when the asynchronous execution notification settings were last modified.
  enable_async_status_log
    boolean    Whether to enable asynchronous invocation status persistence.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2021-03-04T14:50:02+08:00",
  "destination_config": {
    "on_failure": {
      "destination": "FunctionGraph",
      "param": "{\"func_urn\":\"urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:testPython:latest\"}"
    },
    "on_success": {
      "destination": "FunctionGraph",
      "param": "{\"func_urn\":\"urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:testPython:latest\"}"
    }
  },
  "func_urn": "urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194xxxxxxxxxx:function:default:test:latest",
  "last_modified": "2021-03-04T14:50:02+08:00",
  "max_async_event_age_in_seconds": 60,
  "max_async_retry_attempts": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

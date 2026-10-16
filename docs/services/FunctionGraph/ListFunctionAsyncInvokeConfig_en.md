# ListFunctionAsyncInvokeConfig

This API is used to query the asynchronous execution notification settings of a function's all versions.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/async-invoke-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_urn
    required    string    path    Function URN. For details, see the function model description.
  --limit
    optional    string    query    Number of items displayed on each page.
    - If this parameter is not specified or is set to 0, the default value 10 is used. The maximum value is 100. If you set this parameter to a value greater than 100, the value automatically changes to 100.
    - If it is less than 0, an error is reported.
  --marker
    optional    string    query    Final record queried last time.
```

## Examples

```bash
hcloud FunctionGraph ListFunctionAsyncInvokeConfig --cli-profile=profileName --project_id=value --function_urn=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  async_invoke_configs.[N].func_urn
    string    Function URN.
  async_invoke_configs.[N].max_async_event_age_in_seconds
    integer    Maximum validity period of a message. Value range: 60–86,400. Unit: second.
  async_invoke_configs.[N].max_async_retry_attempts
    integer    Maximum number of retry attempts to be made if asynchronous invocation fails. Default value: 3. Value range: 0–8.
  async_invoke_configs.[N].destination_config.on_success.destination
    string    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  async_invoke_configs.[N].destination_config.on_success.param
    string    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  async_invoke_configs.[N].destination_config.on_failure.destination
    string    Object type.
    
    - OBS
    - SMN
    - DIS
    - FunctionGraph
  async_invoke_configs.[N].destination_config.on_failure.param
    string    Parameters (in JSON format) corresponding to the target service.
    
    - OBS: Parameters related to the bucket name, object directory prefix, and object expiration time are included. The object expiration time ranges from 0 to 365 days. If the value is 0, the object will not expire.
    - SMN: The topic_urn parameter is included.
    - DIS: The stream_name parameter is included.
    - FunctionGraph: The func_urn parameter is included.
  async_invoke_configs.[N].created_time
    string    Time when asynchronous execution notification was configured.
  async_invoke_configs.[N].last_modified
    string    Time when the asynchronous execution notification settings were last modified.
  async_invoke_configs.[N].enable_async_status_log
    boolean    Whether to enable asynchronous invocation status persistence.
  count
    integer    Total number of items.
  page_info.next_marker
    integer    Next read location.
  page_info.previous_marker
    integer    Previous read location.
  page_info.current_count
    integer    Number of items on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "async_invoke_configs": [
    {
      "count": 2,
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
      "func_urn": "urn:fss:{region}:5691ba790e2b46ceb38316xxxxxxxxxx:function:default:test_async:latest",
      "last_modified": "2021-03-04T14:50:02+08:00",
      "max_async_event_age_in_seconds": 60,
      "max_async_retry_attempts": 1,
      "page_info": {
        "current_count": 2,
        "next_marker": 2,
        "previous_marker": 0
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

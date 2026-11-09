# AttachCallbackInstanceLifeCycleHook

This interface is used to call back the lifecycle hook specified by a scaling instance based on the lifecycle action key or based on the instance ID and lifecycle hook name.If your custom operations were successful before the timeout duration elapses, select Abandon or Continue to complete the lifecycle action.If you require more time to complete your custom operations, select Extend Timeout to enable the instance to remain in a wait state for an additional hour.The callback operation can be performed only when the lifecycle hook of the target instance is in HANGING state.

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/callback`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --lifecycle_action_result
    required    string    body    Specifies the lifecycle callback action.
    
    ABANDON: terminates the instance.
    CONTINUE: continues the instance.
    EXTEND: extends the timeout duration, one hour each time.
  --instance_id
    optional    string    body    Specifies the instance ID.When a lifecycle callback object is specified, this parameter is mandatory if the lifecycle_action_key parameter is not used.
  --lifecycle_action_key
    optional    string    body    Specifies the lifecycle operation token, which is obtained by calling the API for querying instance suspension.When specifying a lifecycle callback object, this field is mandatory if the instance_id parameter is not used. If both this parameter and the instance_id parameter are used, preferentially use this parameter for callback.
  --lifecycle_hook_name
    optional    string    body    Specifies the lifecycle hook name.When a lifecycle callback object is specified, this parameter is mandatory if the lifecycle_action_key parameter is not used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_id": "string",
    "lifecycle_action_key": "23880867-6288-4470-98a8-f8bda096b6c4",
    "lifecycle_action_result": "ABANDON",
    "lifecycle_hook_name": "string"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

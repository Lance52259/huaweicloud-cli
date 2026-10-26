# ShowComponentAction

This API is used to query plug-in action details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/{{component_id}}/action/{{action_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action_id
    required    string    path    ID of the plug-in execution function.
  --component_id
    required    string    path    Plug-in ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --enabled
    required    boolean    query    Whether to enable.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ShowComponentAction/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ShowComponentAction/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "action_id": "value",
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "enabled": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ShowComponentAction/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Response code.
    **Constraints**
    N/A
  message
    string    **Definition**
    Error message in the response.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Whether the response is successful.
    **Constraints**
    N/A
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  data.id
    string    ID of the plug-in execution function.
  data.action_name
    string    Plugin execution function name.
  data.action_desc
    string    Description of the plugin execution function.
  data.action_type
    string    Execution function type. The options are **action**, **connector**, and **manager**.
  data.create_time
    string    Creation time.
  data.creator_name
    string    Creator name.
  data.can_update
    boolean    Whether the upgrade is supported. The options are **true** and**false**.
  data.action_version_id
    string    ID of the currently enabled plugin execution function version.
  data.action_version_name
    string    Alias of the currently enabled custom execution function version.
  data.action_version_number
    string    Current execution function version.
  data.action_enable
    string    Enabled/Disabled.
  data.action_input
    string    Input parameter list of the current execution function version.
  data.action_output
    string    Output parameter list of the current execution function version.
  data.action_versions.[N].id
    string    ID of the plugin execution function version.
  data.action_versions.[N].create_time
    string    Creation time.
  data.action_versions.[N].creator_name
    string    Creator name.
  data.action_versions.[N].update_time
    string    Update time.
  data.action_versions.[N].action_version_name
    string    Alias of the custom execution function version.
  data.action_versions.[N].action_version_number
    string    Execution function version number generated internally, which increases only in an ascending order.
  data.action_versions.[N].action_version_desc
    string    Version description.
  data.action_versions.[N].action_input
    string    Input parameter list of the execution function version.
  data.action_versions.[N].action_output
    string    Output parameter list of the execution function version.
  data.action_versions.[N].action_code
    string    Execution function code.
  data.action_versions.[N].action_status
    string    Version review status
  data.action_versions.[N].action_enable
    string    Enabled/Disabled.
  data.action_versions.[N].debug_result
    string    Debugging result.
  data.action_versions.[N].debug_output
    string    Debug output.
  data.action_versions.[N].debug_log
    string    Debug logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "action_desc": "demo_description",
    "action_enable": "enabled",
    "action_input": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \",\"required\": false,\"readonly\": false}]",
    "action_name": "listHostRoute",
    "action_output": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \",\"required\": false,\"readonly\": false}]",
    "action_type": "action",
    "action_version_id": "c6f3c459-04d6-4d28-bef3-755f62b3f2af",
    "action_version_name": "v1",
    "action_version_number": "v1",
    "action_versions": [
      {
        "action_code": "demo_code",
        "action_enable": "enabled",
        "action_input": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \",\"required\": false,\"readonly\": false}]",
        "action_output": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \",\"required\": false,\"readonly\": false}]",
        "action_status": "approved",
        "action_version_desc": "this is v1",
        "action_version_name": "v1",
        "action_version_number": "v1",
        "create_time": "2024-06-19T19:29:02.000Z+0800",
        "creator_name": "system",
        "debug_log": "Run success",
        "debug_output": "The output is 192.168.1.1",
        "debug_result": "success",
        "id": "c6f3c459-04d6-4d28-bef3-755f62b3f2af",
        "update_time": "2024-06-19T19:29:02.000Z+0800"
      }
    ],
    "can_update": false,
    "create_time": "2024-06-19T19:29:02.000Z+0800",
    "creator_name": "system",
    "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48"
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

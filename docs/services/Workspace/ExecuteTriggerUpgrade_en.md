# ExecuteTriggerUpgrade

Triggers a desktop upgrade task based on the configured parameters.
- Forcible upgrade, version designation, timeout control, and notification are supported.
- The task is executed immediately after being triggered, and is not affected by task scheduling.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/upgrade-task/execute`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --is_force_execute
    required    integer    body    Whether to forcibly upgrade the version. The value can be **0** (no) or **1** (yes).
  --is_notify
    required    integer    body    Whether to enable the notification. The value can be **0** (no) or **1** (yes).
  --target_version
    required    string    body    Target version.
  --description
    optional    string    body    Upgrade task description.
  --desktop_sids.[N]
    optional    array<string>    body    Desktop SID list.
  --extra_params
    optional    string    body    Extended parameter (in JSON format).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExecuteTriggerUpgrade --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExecuteTriggerUpgrade --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "desktop_sids": [
      {}
    ],
    "extra_params": "string",
    "is_force_execute": 0,
    "is_notify": 0,
    "target_version": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExecuteTriggerUpgrade --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

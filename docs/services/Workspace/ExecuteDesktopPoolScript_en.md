# ExecuteDesktopPoolScript

Desktop pool scripts executed in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/script-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --command_content
    optional    string    body    Command to be executed. Either this parameter or script_ids must be set.
  --command_type
    optional    string    body    Command line type. This parameter is mandatory when a command line is executed.
    - POWERSHELL: used by the Windows operating system.
    - BAT: used by the Windows operating system.
    - SHELL: used by the Linux system.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --execution_timeout
    optional    integer    body    Timeout interval for executing the script, in minutes. The default value is 1.
  --gray_count
    optional    integer    body    Number of desktops executed in the first batch. This parameter takes precedence over **gray_desktop_ids**.
  --gray_desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --gray_fail_threshold
    optional    integer    body    Grayscale release failure threshold. When the number of grayscale release failures reaches the value of this parameter, the next batch of tasks will not be executed.
  --post_finish
    optional    string    body    Step to be performed after script execution is complete. The value can be **stop** (shutdown) or **reboot** (restart).
  --pre_start
    optional    string    body    Step performed before script execution.
  --script_ids.[N]
    optional    array<string>    body    Script ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExecuteDesktopPoolScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExecuteDesktopPoolScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "command_content": "string",
    "command_type": "POWERSHELL",
    "desktop_ids": [
      {}
    ],
    "execution_timeout": 0,
    "gray_count": 0,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 0,
    "post_finish": "string",
    "pre_start": "string",
    "script_ids": [
      {}
    ]
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExecuteDesktopPoolScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "00298bb0-104a-4467-9b15-876c6fb7a99f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

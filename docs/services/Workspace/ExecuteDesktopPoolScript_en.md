# ExecuteDesktopPoolScript

Desktop pool scripts executed in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/script-executions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ExecuteDesktopPoolScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExecuteDesktopPoolScript --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "command_content": "value",
    "command_type": "value",
    "desktop_ids": [
      {}
    ],
    "execution_timeout": 1,
    "gray_count": 1,
    "gray_desktop_ids": [
      {}
    ],
    "gray_fail_threshold": 1,
    "post_finish": "value",
    "pre_start": "value",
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

```bash
hcloud Workspace ExecuteDesktopPoolScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

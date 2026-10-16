# ListLifeCycleTypeConfigurations

Queries the Apollo configuration item **life.cycle.type.action** based on the type to obtain the corresponding configuration information. If **type** is not transferred, all configuration items are returned.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/scheduled-tasks/life-cycle-type/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    Triggering condition type. The value can be **POST_CREATE_DESKTOP_SUCCESS** (after the desktop is created), **POST_REBUILD_DESKTOP_SUCCESS** (after the desktop is rebuilt), **POST_REATTACH_DESKTOP_SUCCESS** (after the desktop assignment task for triggering the rebuilding is successfully executed), **POST_DESKTOP_DISCONNECTED** (after the desktop is disconnected), or **POST_DESKTOP_CANNOT_CONNECT** (when the desktop cannot be connected). If this parameter is not transferred, all configuration items are returned.
```

## Examples

```bash
hcloud Workspace ListLifeCycleTypeConfigurations --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}.min_wait_time
    integer    Minimum waiting duration, in minutes.
  {*}.default_wait_time
    integer    Default waiting duration, in minutes.
  {*}.min_exec_time
    integer    Minimum execution period, in minutes.
  {*}.default_exec_time
    integer    Default execution period, in minutes.
  {*}.support_exec_time
    boolean    Whether the execution period is supported.
  {*}.actions.[N].action
    string    Action name. The value can be **STOP** (stopping a desktop), **HIBERNATE** (hibernating a desktop), **REBOOT** (restarting a desktop), or **EXECUTE_SCRIPT** (executing a script).
  {*}.actions.[N].min_wait_time
    integer    Minimum waiting duration, in minutes. If the parameter is not specified, the parent **min_wait_time** is used.
  {*}.actions.[N].default_wait_time
    integer    Default waiting duration, in minutes. If the parameter is not specified, the parent **min_wait_time** is used.
  {*}.actions.[N].min_exec_time
    integer    Minimum execution period, in minutes. If the parameter is not specified, the parent **min_exec_time** is used.
  {*}.actions.[N].default_exec_time
    integer    Default execution period, in minutes. If the parameter is not specified, the parent **default_exec_time** is used.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "POST_CREATE_DESKTOP_SUCCESS": {
    "actions": [
      {
        "action": "STOP"
      },
      {
        "action": "HIBERNATE"
      },
      {
        "action": "REBOOT"
      },
      {
        "action": "EXECUTE_SCRIPT"
      }
    ],
    "default_exec_time": 0,
    "default_wait_time": 0,
    "min_exec_time": 0,
    "min_wait_time": 0
  },
  "POST_DESKTOP_CANNOT_CONNECT": {
    "actions": [
      {
        "action": "STOP"
      },
      {
        "action": "HIBERNATE"
      },
      {
        "action": "REBOOT",
        "default_exec_time": 1440,
        "default_wait_time": 10,
        "min_exec_time": 60,
        "min_wait_time": 3
      },
      {
        "action": "EXECUTE_SCRIPT"
      }
    ],
    "default_exec_time": 1440,
    "default_wait_time": 10,
    "min_exec_time": 0,
    "min_wait_time": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

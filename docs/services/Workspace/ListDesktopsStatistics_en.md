# ListDesktopsStatistics

Statistics on the statuses of general desktops and desktop pools of a tenant. By default, only the total number is collected.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_pool_ids
    optional    array<string>    query    List of desktop pool IDs to be queried.
  --desktop_type
    optional    array<string>    query    Desktop type. If this parameter is left empty, all desktops are queried.
    - **DEDICATED**: common desktops, including exclusive desktops and dedicated desktops.
    - **POOLED**: pooled desktop, that is, desktop in a desktop pool.
  --statistics_type
    optional    array<string>    query    Statistics type. If this parameter is left empty, only the total number of desktops is collected. |- - **attach-state**: statistics by assignment status; **login-state**: statistics by login status; **run-state**: statistics by running status
```

## Examples

1. Run `hcloud Workspace ListDesktopsStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopsStatistics --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_ids": [
      "value1"
    ],
    "desktop_type": [
      "value1"
    ],
    "statistics_type": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListDesktopsStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total number of desktops.
  attach_statistics.attached_num
    integer    Number of assigned desktops.
  attach_statistics.unattached_num
    integer    Number of unassigned desktops.
  attach_statistics.attaching_num
    integer    Number of desktops being assigned.
  attach_statistics.attach_error_num
    integer    Number of desktops that fail to be assigned.
  run_state_statistics.stop_num
    integer    Number of stopped desktops.
  run_state_statistics.active_num
    integer    Number of running desktops.
  run_state_statistics.error_num
    integer    Number of faulty desktops.
  run_state_statistics.hibernated_num
    integer    Number of hibernated desktops.
  login_state_statistics.in_use_num
    integer    Number of desktops in use.
  login_state_statistics.unregistered_num
    integer    Number of unregistered desktops.
  login_state_statistics.unable_to_connect_num
    integer    Number of unregistered desktops.
  login_state_statistics.ready_num
    integer    Number of idle desktops.
  login_state_statistics.disconnected_num
    integer    Number of disconnected desktops.
  desktop_pool_statistics.[N].desktop_pool_id
    string    Desktop pool ID.
  desktop_pool_statistics.[N].desktop_pool_name
    string    Desktop pool name.
  desktop_pool_statistics.[N].total_num
    integer    Total number of desktops.
  desktop_pool_statistics.[N].attach_statistics.attached_num
    integer    Number of assigned desktops.
  desktop_pool_statistics.[N].attach_statistics.unattached_num
    integer    Number of unassigned desktops.
  desktop_pool_statistics.[N].attach_statistics.attaching_num
    integer    Number of desktops being assigned.
  desktop_pool_statistics.[N].attach_statistics.attach_error_num
    integer    Number of desktops that fail to be assigned.
  desktop_pool_statistics.[N].run_state_statistics.stop_num
    integer    Number of stopped desktops.
  desktop_pool_statistics.[N].run_state_statistics.active_num
    integer    Number of running desktops.
  desktop_pool_statistics.[N].run_state_statistics.error_num
    integer    Number of faulty desktops.
  desktop_pool_statistics.[N].run_state_statistics.hibernated_num
    integer    Number of hibernated desktops.
  desktop_pool_statistics.[N].login_state_statistics.in_use_num
    integer    Number of desktops in use.
  desktop_pool_statistics.[N].login_state_statistics.unregistered_num
    integer    Number of unregistered desktops.
  desktop_pool_statistics.[N].login_state_statistics.unable_to_connect_num
    integer    Number of unregistered desktops.
  desktop_pool_statistics.[N].login_state_statistics.ready_num
    integer    Number of idle desktops.
  desktop_pool_statistics.[N].login_state_statistics.disconnected_num
    integer    Number of disconnected desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

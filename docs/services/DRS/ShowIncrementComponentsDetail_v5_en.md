# ShowIncrementComponentsDetail

This API is used to query details about incremental components for an incremental or full+incremental task. For details, see [Querying the Synchronization Progress](https://support.huaweicloud.com/intl/en-us/realtimesyn-drs/drs_10_0007.html).
- This API is available only for data synchronization scenarios from Oracle to GaussDB Distributed, from Oracle to GaussDB Primary/Standby, from GaussDB Distributed to GaussDB Distributed, from GaussDB Distributed to MySQL, from GaussDB Distributed to GaussDB Primary/Standby, from GaussDB Primary/Standby to GaussDB Primary/Standby, from GaussDB Primary/Standby to GaussDB Distributed, from GaussDB Distributed to GaussDB(DWS), from GaussDB Primary/Standby to GaussDB(DWS), from GaussDB Distributed to Oracle, from GaussDB Primary/Standby to Oracle, from Oracle to GaussDB(DWS), and from Oracle to MySQL.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/increment-components-detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowIncrementComponentsDetail/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  update_time
    string    Update time.
  increment_components_list.[N].type
    string    Component type.
    - capture: capture.
    - apply: replay.
  increment_components_list.[N].status
    string    Status.
    - STOPPED: stopped.
    - STARTED: available.
    - STOPPING: stopping.
    - STARTING: starting.
  increment_components_list.[N].start_time
    string    Start time.
  increment_components_list.[N].start_point
    string    Start position.
  increment_components_list.[N].current_point
    string    Current position.
  increment_components_list.[N].resolution_time
    string    Parsing time.
  increment_components_list.[N].delay
    string    Delay, in seconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "increment_components_list": [
    {
      "current_point": "0;0|0",
      "delay": "2",
      "resolution_time": "2023-07-19T03:09:25Z",
      "start_point": "0;0|0",
      "start_time": "2023-07-19T03:09:25Z",
      "status": "STARTED",
      "type": "capture"
    },
    {
      "current_point": "0;0|0",
      "delay": "3",
      "resolution_time": "2023-07-19T03:09:25Z",
      "start_point": "-1",
      "start_time": "2023-07-19T03:09:25Z",
      "status": "STARTED",
      "type": "apply"
    }
  ],
  "update_time": "2023-07-19T03:09:25Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

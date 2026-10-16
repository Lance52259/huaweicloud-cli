# ShowCompareProgress

This API is used to query the comparison progress of a running comparison task.
Note:
- Currently, the comparison progress can be queried only for synchronization tasks and independent verification tasks from MySQL to MySQL, from MySQL to GaussDB Primary/Standby, from GaussDB Distributed to GaussDB Distributed, from GaussDB Primary/Standby to MySQL, from GaussDBv1 to GaussDB Primary/Standby, and from GaussDB Primary/Standby to GaussDBv1.
- This function is available for running row comparison and value comparison.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/compare-progress/{{compare_job_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
    -**en-us**: English
    -**zh-cn**: Chinese
  --compare_job_id
    required    string    path    ID of a comparison task.
  --job_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud DRS ShowCompareProgress/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  full_info.progress
    number    Progress of incremental data comparison, in percentage.
  full_info.src_speed
    string    Speed of full data comparison.
  full_info.recheck_entities
    integer    Number of inconsistent rows to be reviewed.
  incre_info.delay
    number    Incremental comparison delay. If the delay is 0, all incremental data has been compared.
  incre_info.src_speed
    string    Speed of incremental data comparison.
  incre_info.rps
    integer    Number of rows compared per second.
  incre_info.log_point
    string    Incremental comparison position.
  incre_info.recheck_entities
    integer    Number of inconsistent rows to be reviewed.
  global_info.src_speed
    string    Global comparison speed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "full_info": {
    "progress": 100,
    "recheck_entities": 0,
    "src_speed": "0.00B/s"
  },
  "global_info": {
    "src_speed": "0.00B/s"
  },
  "incre_info": {
    "delay": 9.58,
    "log_point": "951de1d2-61ee-11f0-8081-fa163ef20ddd:51",
    "recheck_entities": 0,
    "rps": 0,
    "src_speed": "0.00B/s"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task information not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

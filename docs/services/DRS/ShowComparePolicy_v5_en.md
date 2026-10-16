# ShowComparePolicy

This API is used to query the comparison policy.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/compare-policy`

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
hcloud DRS ShowComparePolicy/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  period
    string    Comparison time.
  status
    string    Status of the comparison policy.
    - OPEN: enabled.
    - CLOSED: disabled.
    - NO_SUPPORT: not supported.
  begin_time
    string    Comparison start time.
  end_time
    string    Comparison end time.
  compare_type.[N]
    array<string>    Comparison type.
    - object_comparison: Object comparison.
    - lines: Row comparison.
    - account: Account-level comparison.
  next_compare_time
    string    Next comparison time (UTC), for example, 2023-06-12T08:00:00Z.
  compare_policy
    string    Comparison policy.
    - normal: common comparison.
    - manyToOne: many-to-one comparison.
  interval_hour
    integer    Interval.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "08:00:00",
  "compare_policy": "normal",
  "compare_type": [
    "lines",
    "account",
    "object_comparison"
  ],
  "end_time": "10:00:00",
  "next_compare_time": "2023-06-12T08:00:00Z",
  "period": "* * 1,2,3,4,5,6,7",
  "status": "OPEN"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowDeadLockTrend

Show deadlock trend

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-trend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    integer    query    End timestamp ms
  --start_time
    required    integer    query    Start timestamp ms
```

## Examples

```bash
hcloud DAS ShowDeadLockTrend --cli-profile=profileName --project_id=value --instance_id=value --end_time=1 --start_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  interval_millis
    integer    Time interval (ms)
  trend_list.[N].occurrence_time
    integer    Occurrence time
  trend_list.[N].total_deadlock_count
    integer    Deadlock total count
  trend_list.[N].key_deadlock_count
    integer    key deadlock count
  trend_list.[N].object_deadlock_count
    integer    object deadlock count
  trend_list.[N].rid_deadlock_count
    integer    rid deadlock count
  trend_list.[N].page_deadlock_count
    integer    page deadlock count
  trend_list.[N].compile_deadlock_count
    integer    compile deadlock count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

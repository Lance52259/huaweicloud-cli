# ShowLockBlockingStatistics

Query the lock blocking statistics.
Only SQL Server DB instances are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/lock-blocking/get-lock-blocking-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --current_time
    required    integer    query    Current time in Unix timestamp format, in milliseconds
```

## Examples

```bash
hcloud DAS ShowLockBlockingStatistics --cli-profile=profileName --project_id=value --instance_id=value --current_time=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  last_day_count
    integer    Total number of lock blocking in the last day
  last_week_count
    integer    Total number of lock blocking in the last week
  last_two_week_count
    integer    Total number of lock blocking in the last 2 weeks
  last_month_count
    integer    Total number of lock blocking in the last month
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "last_day_count": 4,
  "last_month_count": 4,
  "last_two_week_count": 4,
  "last_week_count": 4
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

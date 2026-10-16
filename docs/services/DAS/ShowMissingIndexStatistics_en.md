# ShowMissingIndexStatistics

get missing index statistics

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowMissingIndexStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  collect_time
    integer    collection time (ms)
  total_missing_index_count
    integer    total missing index count
  user_impact_gt80_count
    integer    count of performance tips greater than 80%
  last_day_accessed_count
    integer    user access count in the past day
  last_week_accessed_count
    integer    user access count in the past week
  last_two_week_accessed_count
    integer    user access count in the past 2 weeks
  last_month_accessed_count
    integer    user access count in the past month
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

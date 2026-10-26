# ListAlarmStatistics

Number of alarms at each severity.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/statistics/alarms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListAlarmStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  critical_count
    integer    Total number of critical alarm records.
  major_count
    integer    Total number of major alarm records.
  minor_count
    integer    Total number of minor alarm records.
  info_count
    integer    Total number of warning alarm records.
  total
    integer    Total number of alarm records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "critical_count": 100,
  "info_count": 100,
  "major_count": 100,
  "minor_count": 100,
  "total": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

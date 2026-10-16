# ListHistoryOnlineInfoNew

Queries the number of login users. All query parameters cannot be left empty.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connections/online-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    End time of the query. If this parameter is specified, all login records before the specified time are returned. An example format is 2016-08-20T21:11Z. If the start time is not empty, the end time is mandatory. Query by type takes precedence over query by time. Use either query by type or query by time.
  --query_type
    optional    string    query    Query type. Query by type takes precedence over query by time. Use either query by type or query by time.
    - **MONTH**: query by month
    - **WEEK**: query by week
    - **DAY**: query by day
  --start_time
    optional    string    query    Start time of the query. If this parameter is specified, all login records after the specified time are returned. An example format is 2016-08-20T21:11Z. If the end time is not empty, the start time is mandatory. Query by type takes precedence over query by time. Use either query by type or query by time.
```

## Examples

```bash
hcloud Workspace ListHistoryOnlineInfoNew --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  time_counts.[N]
    array<string>    Returns information about previous logins. The query time and count are separated by a colon (:). If the query is performed by day or the time segment is within the same day, the query time is counted by hour. Otherwise, the query time is counted by day.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "time_counts": [
    "00:00 : 0",
    "01:00 : 0",
    "02:00 : 0",
    "03:00 : 0",
    "04:00 : 0",
    "05:00 : 0",
    "06:00 : 0",
    "07:00 : 0",
    "08:00 : 0",
    "09:00 : 0",
    "10:00 : 0"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

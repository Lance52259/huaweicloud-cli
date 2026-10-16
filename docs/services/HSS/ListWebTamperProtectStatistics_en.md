# ListWebTamperProtectStatistics

This API is used to query container WTP statistics.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/webtamper/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --begin_time
    optional    integer    query    **Definition**
    Start time, which is a 13-digit timestamp.
    **Constraints**
    The value must be earlier than or equal to **end_time**. If **end_time** is not specified, the current time is used as the query time by default.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    End time, which is a 13-digit timestamp.
    **Constraints**
    The value must be greater than or equal to **begin_time**. If **begin_time** is not specified, the query starts from timestamp 0.
    **Range**
    The value ranges from 0 to 9223372036854775807 (UTC time, starting from 1970-01-01 00:00:00).
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
```

## Examples

```bash
hcloud HSS ListWebTamperProtectStatistics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  protect_failed_nums
    integer    Number of protection failures.
  redundant_nums
    integer    Number of redundant protection quotas.
  unprotect_nums
    integer    Number of unprotected assets.
  protected_nums
    integer    Number of protected assets.
  protect_total_nums
    integer    Total number of protected assets.
  protected_event_nums
    integer    Number of protection events.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "protect_failed_nums": 1,
  "protect_total_nums": 12,
  "protected_event_nums": 3,
  "protected_nums": 2,
  "redundant_nums": 2,
  "unprotect_nums": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListMonthlyOperationReports

This API is used to query the monthly operations report list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/operational-report/reports`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

```bash
hcloud HSS ListMonthlyOperationReports --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].hss_visit_days
    integer    **Definition**
    Number of days when a user accesses HSS
    **Range**
    Minimum value: 0; maximum value: 365
  data_list.[N].workload_beat_rate
    number    **Definition**
    The percentage of users whose vulnerability or alarm handling performance is lower than the current user's performance. (The higher percentage is displayed.)
    **Range**
    Minimum value: 0; maximum value: 1
  data_list.[N].user_name
    string    **Definition**
    Username
    **Range**
    Length: 0 to 128 characters
  data_list.[N].current_month_start
    integer    **Definition**
    Timestamp at the beginning of the current month.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].current_month_end
    integer    **Definition**
    Timestamp at the end of the current month.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  data_list.[N].handled_security_event_num
    integer    **Definition**
    Number of handled security events.
    **Range**
    Minimum value: 0; maximum value: 2147483647
  data_list.[N].total_workload_beat_rate
    number    **Definition**
    The percentage of users whose security issue handling performance is lower than the current user's performance.
    **Range**
    Minimum value: 0; maximum value: 1
  data_list.[N].title
    string    **Definition**
    Title
    **Range**
    - **vul-fix-master**: Master of Vulnerability Management
    - **vul-fix-expert**: Vulnerability Virtuoso
    - **baseline-handle**: Master of Secure Configurations
    - **malware-file**: Antivirus Pioneer
    - **ransomware-event**: Ransomware Fighter
    - **web-tamper-event**: Website Guardian
  data_list.[N].report_id
    string    **Definition**
    Time string.
    **Range**
    Length: 0 to 32 characters
  data_list.[N].current_month
    integer    **Definition**
    Current month.
    **Range**
    Minimum value: 1; maximum value: 12
  data_list.[N].work
    string    **Definition**
    Handled security issue type. (The type with the highest percentage of users whose performance is lower than the current user's performance is displayed.)
    **Range**
    -**vul-fix**: vulnerability fixing
    - **baseline-handle**: baseline handling
    - **event-handle**: intrusion handling
  data_list.[N].create_time
    integer    **Definition**
    Report generation timestamp.
    **Range**
    Minimum value: 0; maximum value: 9223372036854775807
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10000
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "create_time": 1756659606563,
      "current_month": 8,
      "current_month_end": 1756655999999,
      "current_month_start": 1753977600000,
      "handled_security_event_num": 2025,
      "hss_visit_days": 31,
      "report_id": "2025-08",
      "title": "malware-file",
      "total_workload_beat_rate": 0.974359,
      "user_name": "scc_hss_g00840938_01",
      "work": "event-handle",
      "workload_beat_rate": 0.99
    }
  ],
  "total_num": 15
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

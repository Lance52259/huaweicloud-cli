# ShowMonthlyOperaReportNotifyInfo

This API is used to query the status of a user's monthly operations dialog box.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/operational-report/notification`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud HSS ShowMonthlyOperaReportNotifyInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    close: The dialog box is not displayed.
    open: Display a dialog box.
  title
    string    Title
    -vul-fix-master: vulnerability fixing master
    -vul-fix-expert: vulnerability fixing expert
    -baseline-fix: risky configuration repair expert
    -malware-file: antivirus expert
    -ransomware-event: ransomware protection expert
    -web-tamper-event: website guard
  report_id
    string    Unique ID of the current user, which is the report time. The returned string is 2024-04.
  current_month
    integer    Current month: 6
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_month": 8,
  "report_id": "2025-08",
  "status": "close",
  "title": "malware-file"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

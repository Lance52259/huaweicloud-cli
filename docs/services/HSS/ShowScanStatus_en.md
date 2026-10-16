# ShowScanStatus

This API is used to query the manual scan status.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/host-management/{{host_id}}/scan-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Manual detection
    **Constraints**
    N/A
    **Range**
    - pwd: weak password detection
    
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
hcloud HSS ShowScanStatus --cli-profile=profileName --project_id=value --host_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scan_status
    string    **Definition**
    Manual scan status
    **Range**
    - **neverscan**: no scan task
    - **scanning**: scanning
    - scanned: The scan is complete.
    - **failed**: The scan failed.
    - over_time: The scan timed out (the scan time exceeds 30 minutes).
    - longscanning: The scan timed out (the scan time exceeds 60 minutes).
  scaned_time
    integer    **Definition**
    Time when the check was completed.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scan_status": "scaned",
  "scaned_time": 1663851554917
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowVulScanTaskEstimatedTime

This API is used to query the estimated vulnerability scan time.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vulnerability/scan/task/estimated-time`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --agent_ids.[N]
    optional    array<string>    body    **Definition**
    List of agents to be checked.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 256 characters.
    **Default Value**
    N/A
  --manual_scan_type.[N]
    optional    array<string>    body    **Definition**
    Manual vulnerability detection type.
    **Constraints**
    N/A
    **Range**
      - **linux_vul**: Linux vulnerabilities
      - **windows_vul**: Windows vulnerabilities
    - **web_cms**: Web-CMS vulnerabilities
    - **app_vul**: application vulnerabilities
    - **urgent_vul**: emergency vulnerabilities
    
    **Default Value**
    N/A
  --range_type
    optional    string    body    **Definition**
    Server range to be checked
    **Constraints**
    N/A
    **Range**
    - **all_host**
    - **specific_host**
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ShowVulScanTaskEstimatedTime --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowVulScanTaskEstimatedTime --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agent_ids": [
      {}
    ],
    "manual_scan_type": [
      {}
    ],
    "range_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS ShowVulScanTaskEstimatedTime --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  queue_time
    integer    **Definition**
    Waiting time for vulnerability scan, in minutes.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 9223372036854775807 characters.
    **Default Value**
    N/A
  run_time
    integer    **Definition**
    Time required for executing the task, in minutes.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 9223372036854775807 characters.
    **Default Value**
    N/A
  total_time
    integer    **Definition**
    Total duration from the current time to the time when the task ends, in minutes.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 9223372036854775807 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "queue_time": 147483647,
  "run_time": 147483647,
  "total_time": 147483647
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListSecGuardList

Query the artifact security scanning tasks.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/sec-guard/task/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --date
    optional    integer    query    **Definition**:
    Query tasks within XX days.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    **1**.
  --page_no
    optional    integer    query    **Definition**:
    Number of pages in a pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–2,147,483,647
    **Default value**:
    1
  --page_size
    optional    integer    query    **Definition**:
    Number of records on each page during the pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–100
    **Default value**:
    **10**
```

## Examples

```bash
hcloud CodeArtsArtifact ListSecGuardList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.task
    integer    **Definition**
    Number of scans.
    **Range**
    N/A.
  result.artifact
    integer    **Definition**
    Number of scanned artifacts.
    **Range**
    N/A.
  result.opensource.critical
    integer    **Definition**
    Critical vulnerabilities.
    **Range**
    N/A.
  result.opensource.high
    integer    **Definition**
    High-risk vulnerabilities.
    **Range**
    N/A.
  result.opensource.medium
    integer    **Definition**
    Medium-risk vulnerabilities.
    **Range**
    N/A.
  result.opensource.low
    integer    **Definition**
    Low-risk vulnerabilities.
    **Range**
    N/A.
  result.virus
    integer    **Definition**
    Virus files.
    **Range**
    N/A.
  result.malware.high
    integer    **Definition**
    High-risk malicious code files.
    **Range**
    N/A.
  result.malware.medium
    integer    **Definition**
    Medium-risk malicious code files.
    **Range**
    N/A.
  result.malware.low
    integer    **Definition**
    Low-risk malicious code files.
    **Range**
    N/A.
  result.total
    integer    **Definition**
    Total number of scans.
    **Range**
    N/A.
  result.list.[N].task_id
    string    **Definition**
    Task ID.
    **Range**
    N/A.
  result.list.[N].task_name
    string    **Definition**
    Task name.
    **Range**
    N/A.
  result.list.[N].scan_path
    string    **Definition**
    File scan path.
    **Range**
    N/A.
  result.list.[N].file_name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.list.[N].display_name
    string    **Definition**
    Display name.
    **Range**
    N/A.
  result.list.[N].path
    string    **Definition**
    Path.
    **Range**
    N/A.
  result.list.[N].created_time
    string    **Definition**
    Creation time.
    **Range**
    N/A.
  result.list.[N].opensource.critical
    integer    **Definition**
    Critical vulnerabilities.
    **Range**
    N/A.
  result.list.[N].opensource.high
    integer    **Definition**
    High-risk vulnerabilities.
    **Range**
    N/A.
  result.list.[N].opensource.medium
    integer    **Definition**
    Medium-risk vulnerabilities.
    **Range**
    N/A.
  result.list.[N].opensource.low
    integer    **Definition**
    Low-risk vulnerabilities.
    **Range**
    N/A.
  result.list.[N].virus
    integer    **Definition**
    Virus files.
    **Range**
    N/A.
  result.list.[N].malware.high
    integer    **Definition**
    High-risk malicious code files.
    **Range**
    N/A.
  result.list.[N].malware.medium
    integer    **Definition**
    Medium-risk malicious code files.
    **Range**
    N/A.
  result.list.[N].malware.low
    integer    **Definition**
    Low-risk malicious code files.
    **Range**
    N/A.
  result.list.[N].status
    string    **Definition**
    Status.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "artifact": 0,
    "list": [
      {
        "created_time": "string",
        "display_name": "string",
        "file_name": "string",
        "malware": {
          "high": 0,
          "low": 0,
          "medium": 0
        },
        "opensource": {
          "critical": 0,
          "high": 0,
          "low": 0,
          "medium": 0
        },
        "path": "string",
        "scan_path": "string",
        "status": "string",
        "task_id": "string",
        "task_name": "string",
        "virus": 0
      }
    ],
    "malware": {
      "high": 0,
      "low": 0,
      "medium": 0
    },
    "opensource": {
      "critical": 0,
      "high": 0,
      "low": 0,
      "medium": 0
    },
    "task": 0,
    "total": 0,
    "virus": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

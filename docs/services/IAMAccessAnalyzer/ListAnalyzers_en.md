# ListAnalyzers

Retrieving a List of Analyzers.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
  --type
    optional    string    query    Type of an access analyzer.
    - **account**: account-level external access analyzer
    - **organization**: organization-level external access analyzer
    - **account_unused_access**: account-level unused access analyzer
    - **organization_unused_access**: organization-level unused access analyzer
    - **account_privilege_escalation**: account-level privilege escalation access analyzer
    - **account_iam_best_practice**: account-level IAM best practice analyzer
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListAnalyzers --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analyzers": [
    {
      "created_at": "2023-09-07T07:26:23.440Z",
      "id": "{analyzer_id}",
      "last_analyzed_resource": "iam::{domain_id}:agency:{agency_name}",
      "last_resource_analyzed_at": "2023-09-07T07:26:23.440Z",
      "name": "my-analyzer",
      "status": "active",
      "tags": [
        {
          "key": "key-1",
          "value": "value-1"
        }
      ],
      "type": "account",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:analyzer:{analyzer_id}"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

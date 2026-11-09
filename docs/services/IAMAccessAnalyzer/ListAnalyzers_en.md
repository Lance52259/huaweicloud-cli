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

Successful response (HTTP 200) fields:

```text
  analyzers.[N].configuration.unused_access.unused_access_age
    integer    Preset number of days for generating findings
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    array<string>    Unique ID of an account.
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    string    Tag key
  analyzers.[N].configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    string    String value associated with the tag key
  analyzers.[N].created_at
    string    Time when an analyzer is created
  analyzers.[N].id
    string    Unique identifier of an analyzer
  analyzers.[N].last_analyzed_resource
    string    Unique identifier of the resource that was recently analyzed
  analyzers.[N].last_resource_analyzed_at
    string    Last time when the access was analyzed
  analyzers.[N].last_all_analyzed_at
    string    Last time when all resources were analyzed.
  analyzers.[N].name
    string    Name of an analyzer
  analyzers.[N].organization_id
    string    Organization ID
  analyzers.[N].status
    string    Status of an access analyzer.
    - **active**: The analyzer is activated.
    - **creating**: The analyzer is being created.
    - **disabled**: The analyzer is disabled.
    - **failed**: Failed to create the analyzer.
  analyzers.[N].status_reason.code
    string    Reason for the analyzer status.
    - **delegated_administrator_deregistered**: The delegated administrator is not registered.
    - **trusted_service_disabled**: The trusted service is disabled.
    - **internal_error**: There is an internal error.
    - **organization_deleted**: The organization has been deleted.
    - **service_linked_agency_creation_failed**: The service-linked agency fails to be created.
  analyzers.[N].status_reason.details
    string    Reason details for the status of the analyzer
  analyzers.[N].tags.[N].key
    string    Tag key
  analyzers.[N].tags.[N].value
    string    String value associated with the tag key
  analyzers.[N].type
    string    Type of an access analyzer.
    - **account**: account-level external access analyzer
    - **organization**: organization-level external access analyzer
    - **account_unused_access**: account-level unused access analyzer
    - **organization_unused_access**: organization-level unused access analyzer
    - **account_privilege_escalation**: account-level privilege escalation access analyzer
    - **account_iam_best_practice**: account-level IAM best practice analyzer
  analyzers.[N].urn
    string    Unique resource identifier of an analyzer
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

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

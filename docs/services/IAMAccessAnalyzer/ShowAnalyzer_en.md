# ShowAnalyzer

Retrieve information about the specified analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowAnalyzer --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  analyzer.configuration.unused_access.unused_access_age
    integer    Preset number of days for generating findings
  analyzer.configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    array<string>    Unique ID of an account.
  analyzer.configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    string    Tag key
  analyzer.configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    string    String value associated with the tag key
  analyzer.created_at
    string    Time when an analyzer is created
  analyzer.id
    string    Unique identifier of an analyzer
  analyzer.last_analyzed_resource
    string    Unique identifier of the resource that was recently analyzed
  analyzer.last_resource_analyzed_at
    string    Last time when the access was analyzed
  analyzer.last_all_analyzed_at
    string    Last time when all resources were analyzed.
  analyzer.name
    string    Name of an analyzer
  analyzer.organization_id
    string    Organization ID
  analyzer.status
    string    Status of an access analyzer.
    - **active**: The analyzer is activated.
    - **creating**: The analyzer is being created.
    - **disabled**: The analyzer is disabled.
    - **failed**: Failed to create the analyzer.
  analyzer.status_reason.code
    string    Reason for the analyzer status.
    - **delegated_administrator_deregistered**: The delegated administrator is not registered.
    - **trusted_service_disabled**: The trusted service is disabled.
    - **internal_error**: There is an internal error.
    - **organization_deleted**: The organization has been deleted.
    - **service_linked_agency_creation_failed**: The service-linked agency fails to be created.
  analyzer.status_reason.details
    string    Reason details for the status of the analyzer
  analyzer.tags.[N].key
    string    Tag key
  analyzer.tags.[N].value
    string    String value associated with the tag key
  analyzer.type
    string    Type of an access analyzer.
    - **account**: account-level external access analyzer
    - **organization**: organization-level external access analyzer
    - **account_unused_access**: account-level unused access analyzer
    - **organization_unused_access**: organization-level unused access analyzer
    - **account_privilege_escalation**: account-level privilege escalation access analyzer
    - **account_iam_best_practice**: account-level IAM best practice analyzer
  analyzer.urn
    string    Unique resource identifier of an analyzer
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "analyzer": {
    "created_at": "2023-09-07T07:51:10.502Z",
    "id": "{analyzer_id}",
    "last_analyzed_resource": "iam::{domain_id}:agency:{agency_name}",
    "last_resource_analyzed_at": "2023-09-07T07:51:10.502Z",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

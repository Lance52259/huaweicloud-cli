# ListArchiveRules

Retrieve a list of archive rules created for the specified analyzer.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/archive-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
```

## Examples

```bash
hcloud IAMAccessAnalyzer ListArchiveRules --cli-profile=profileName --analyzer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  archive_rules.[N].created_at
    string    Time when an archive rule is created
  archive_rules.[N].filters.[N].criterion.contains.[N]
    array<string>    Matching the "contains" operator in the filter
  archive_rules.[N].filters.[N].criterion.eq.[N]
    array<string>    Matching the "eq" operator in the filter
  archive_rules.[N].filters.[N].criterion.exists
    boolean    Matching the "exists" operator in the filter
  archive_rules.[N].filters.[N].criterion.neq.[N]
    array<string>    Matching the "neq" operator in the filter
  archive_rules.[N].filters.[N].key
    string    Filter key.
    - **resource**: resource URN
    - **resource_type**: resource type
    - **resource_owner_account**: resource owner account
    - **is_public**: public access permission
    - **id**: finding ID
    - **status**: finding type
    - **principal_type**
    - **principal_identifier**
    - **change_type**: finding status change
    - **existing_finding_id**: ID of an existing finding
    - **existing_finding_status**: status of an existing finding
    - **condition.g:PrincipalUrn**: principal URN
    - **condition.g:PrincipalId**: principal ID
    - **condition.g:PrincipalAccount**: principal account
    - **condition.g:PrincipalOrgId**: principal organization ID
    - **condition.g:PrincipalOrgPath**: principal organization path
    - **condition.g:PrincipalOrgManagementAccountId**: principal organization management account ID
    - **condition.g:SourceIp**: source IP address
    - **condition.g:SourceVpc**: source VPC
    - **condition.g: SourceVpce**: source VPC endpoint
    - **finding_type**: finding type
  archive_rules.[N].id
    string    Unique resource identifier of an archive rule
  archive_rules.[N].name
    string    Name of the archive rule
  archive_rules.[N].updated_at
    string    Time when the archive rule was last updated
  archive_rules.[N].urn
    string    Unique identifier of an archive rule
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "archive_rules": [
    {
      "created_at": "2023-09-07T08:35:41.997Z",
      "filters": [
        {
          "criterion": {
            "eq": [
              "iam:agency"
            ]
          },
          "key": "resource_type"
        }
      ],
      "id": "{archive_rule_id}",
      "name": "my-archive-rules",
      "updated_at": "2023-09-07T08:35:41.997Z",
      "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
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

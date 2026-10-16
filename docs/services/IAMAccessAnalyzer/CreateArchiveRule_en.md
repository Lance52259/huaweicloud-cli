# CreateArchiveRule

Create an archive rule for the specified analyzer. The archive rule will automatically archive new findings that meet the criteria you define when you create the rule.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/archive-rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --filters.[N].key
    required    string    body    Filter key.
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
  --name
    required    string    body    Name of the archive rule
  --filters.[N].criterion.contains.[N]
    optional    array<string>    body    Matching the "contains" operator in the filter
  --filters.[N].criterion.eq.[N]
    optional    array<string>    body    Matching the "eq" operator in the filter
  --filters.[N].criterion.exists
    optional    boolean    body    Matching the "exists" operator in the filter
  --filters.[N].criterion.neq.[N]
    optional    array<string>    body    Matching the "neq" operator in the filter
```

## Examples

1. Run `hcloud IAMAccessAnalyzer CreateArchiveRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateArchiveRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "filters": [
      {
        "criterion": {
          "contains": [
            {}
          ],
          "eq": [
            {}
          ],
          "exists": true,
          "neq": [
            {}
          ]
        },
        "key": "value"
      }
    ],
    "name": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer CreateArchiveRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "{archive_rule_id}",
  "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

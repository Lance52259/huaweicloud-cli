# UpdateArchiveRule

Update the Criteria and Values of the Specified Archive Rule.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `PUT /v5/analyzers/{{analyzer_id}}/archive-rules/{{archive_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --archive_rule_id
    required    string    path    Unique identifier of an archive rule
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer UpdateArchiveRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer UpdateArchiveRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
        "key": "resource"
      }
    ]
  },
  "path": {
    "analyzer_id": "value",
    "archive_rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer UpdateArchiveRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

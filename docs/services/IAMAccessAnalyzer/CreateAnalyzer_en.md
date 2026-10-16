# CreateAnalyzer

Create an analyzer for your account or organization.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Name of an analyzer
  --type
    required    string    body    Type of an access analyzer.
    - **account**: account-level external access analyzer
    - **organization**: organization-level external access analyzer
    - **account_unused_access**: account-level unused access analyzer
    - **organization_unused_access**: organization-level unused access analyzer
    - **account_privilege_escalation**: account-level privilege escalation access analyzer
    - **account_iam_best_practice**: account-level IAM best practice analyzer
  --configuration.unused_access.unused_access_age
    optional    integer    body    Preset number of days for generating findings
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].account_ids.[N]
    optional    array<string>    body    Account ID list.
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].key
    optional    string    body    Tag key
  --configuration.unused_access.unused_analysis_rule.exclusions.[N].resource_tags.[N].value
    optional    string    body    String value associated with the tag key
  --tags.[N].key
    optional    string    body    Tag key
  --tags.[N].value
    optional    string    body    String value associated with the tag key
```

## Examples

1. Run `hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "configuration": {
      "unused_access": {
        "unused_access_age": 1,
        "unused_analysis_rule": {
          "exclusions": [
            {
              "account_ids": [
                {}
              ],
              "resource_tags": [
                {
                  "key": "value",
                  "value": "value"
                }
              ]
            }
          ]
        }
      }
    },
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "type": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "{analyzer_id}",
  "urn": "AccessAnalyzer:{region_id}:{domain_id}:analyzer:{analyzer_id}"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

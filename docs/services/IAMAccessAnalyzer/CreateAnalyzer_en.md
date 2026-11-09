# CreateAnalyzer

Create an analyzer for your account or organization.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    optional    array<string>    body    Unique ID of an account.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": {
      "unused_access": {
        "unused_access_age": 0,
        "unused_analysis_rule": {
          "exclusions": [
            {
              "account_ids": [
                {}
              ],
              "resource_tags": [
                {
                  "key": "string",
                  "value": "string"
                }
              ]
            }
          ]
        }
      }
    },
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "type": "account"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer CreateAnalyzer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  id
    string    Unique identifier of an analyzer
  urn
    string    Unique resource identifier of an analyzer
```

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

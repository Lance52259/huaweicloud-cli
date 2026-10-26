# ValidatePolicy

Validate a policy and return a list of findings.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/policies/validate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned message. The default value is 'zh-cn'.
    - **zh-cn**: Chinese
    - **en-us**: English
  --limit
    optional    integer    query    Maximum number of results on a page
  --marker
    optional    string    query    Page marker
  --policy_document
    required    string    body    JSON policy document
  --policy_type
    required    string    body    Type of the policy to be validated.
    - **identity_policy**: identity policy
    - **resource_policy**: resource policy
    - **service_control_policy**: service control policy
    - **resource_control_policy**: resource control policy
    - **network_control_policy**: network control policy
  --validate_policy_resource_type
    optional    string    body    The type of resource to attach to your resource policy.
    - **iam:agency**: IAM agency
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer ValidatePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_document": "value",
    "policy_type": "value",
    "validate_policy_resource_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "findings": [
    {
      "finding_details": "Fix Json syntax error in index 0, row 1, column 0.",
      "finding_type": "error",
      "issue_code": "JSON_SYNTAX_ERROR",
      "learn_more_link": "https://{endpoint}/section0",
      "locations": [
        {
          "path": [],
          "span": {
            "end": {
              "column": 1,
              "line": 1,
              "offset": 1
            },
            "start": {
              "column": 0,
              "line": 1,
              "offset": 0
            }
          }
        }
      ]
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

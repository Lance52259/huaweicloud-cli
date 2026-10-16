# ValidatePolicy

Validate a policy and return a list of findings.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/policies/validate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud IAMAccessAnalyzer ValidatePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

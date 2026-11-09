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
    "policy_document": "string",
    "policy_type": "identity_policy",
    "validate_policy_resource_type": "iam:agency"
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

Successful response (HTTP 200) fields:

```text
  findings.[N].finding_details
    string    A localized message that explains the finding and provides guidance on how to address it.
  findings.[N].finding_type
    string    Impact level.
    - **security_warning**: There are security risks, which may be caused by overly permissive access.
    - **error**: There are errors that prevent the policy from functioning, such as syntax errors or invalid parameters. If an error occurs, the policy cannot be created.
    - **warning**: There are warnings that prevent the policy from functioning, such as a mismatch between a parameter type and a value. The policy can still be created even if there is a warning.
    - **suggestion**: There are suggestions for the policy to achieve expected results. For example, suggestions are given when there are empty arrays or empty objects.
  findings.[N].issue_code
    string    Provides an identifier of the issue associated with the validation check findings
  findings.[N].learn_more_link
    string    Links to related documents associated with the validation check findings
  findings.[N].locations.[N].path.[N].index
    integer    Index in a JSON array, starting from 0
  findings.[N].locations.[N].path.[N].key
    string    Key in a JSON object
  findings.[N].locations.[N].path.[N].substring.start
    integer    Start index of the substring, starting from 0. The value 0 indicates the first character
  findings.[N].locations.[N].path.[N].substring.length
    integer    Length of the substring
  findings.[N].locations.[N].path.[N].value
    string    Value associated with a given key in a JSON object
  findings.[N].locations.[N].span.start.line
    integer    Line of the position, starting from 1
  findings.[N].locations.[N].span.start.column
    integer    Column of the position, starting from 0
  findings.[N].locations.[N].span.start.offset
    integer    Offset within the policy that corresponds to the position, starting from 0
  findings.[N].locations.[N].span.end.line
    integer    Line of the position, starting from 1
  findings.[N].locations.[N].span.end.column
    integer    Column of the position, starting from 0
  findings.[N].locations.[N].span.end.offset
    integer    Offset within the policy that corresponds to the position, starting from 0
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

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

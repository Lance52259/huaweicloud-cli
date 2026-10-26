# ListRules

This API queries the rule list based on conditions such as the language and problem level.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
  --rule_languages
    optional    string    query    Language corresponding to the rule.
  --rule_severity
    optional    string    query    Defect level. The options are as follows: 0: critical; 1: major; 2: minor; 3: warning.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck ListRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ListRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "rule_languages": "value",
    "rule_severity": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  info.[N].rule_set
    string    Rule Set Specification Classification
  info.[N].rule_id
    string    Rule ID.
  info.[N].rule_language
    string    Rule Language
  info.[N].rule_name
    string    Rule Name
  info.[N].rule_severity
    string    Rule Problem Severity
  info.[N].rule_tages
    string    Rule Tag
  info.[N].right_example
    string    Correct Example
  info.[N].error_example
    string    Negative example
  info.[N].revise_opinion
    string    Resolution suggestions
  info.[N].rule_desc
    string    Description
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "info": [
    {
      "error_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === b) {//The comparison result is always false.\n  // ...\n}\n\u003c/pre\u003e",
      "revise_opinion": "None",
      "right_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a == b) {\n  // ...\n}\n\u003c/pre\u003e\n\u003cp\u003eor\u003c/p\u003e\n\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === Number(b)) {\n  // ...\n}\n\u003c/pre\u003e",
      "rule_desc": "\u003cp\u003e uses the constant operator (\u003ccode\u003e===\u003c/code\u003e) to compare different types. The result is always \u003ccode\u003efalse\u003c/code\u003e. \u003c/p\u003e",
      "rule_id": "2561",
      "rule_language": "Java",
      "rule_name": "\"=+\" cannot be replaced by \"+=\".",
      "rule_set": "HuaWeiJava",
      "rule_severity": "1",
      "rule_tages": "bug"
    },
    {
      "error_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === b) {//The comparison result is always false.\n  // ...\n}\n\u003c/pre\u003e",
      "revise_opinion": "None",
      "right_example": "\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a == b) {\n  // ...\n}\n\u003c/pre\u003e\n\u003cp\u003eor\u003c/p\u003e\n\u003cpre\u003e\nvar a = 8;\nvar b = \"8\";\n\nif (a === Number(b)) {\n  // ...\n}\n\u003c/pre\u003e",
      "rule_desc": "\u003cp\u003e uses the constant operator (\u003ccode\u003e===\u003c/code\u003e) to compare different types. The result is always \u003ccode\u003efalse\u003c/code\u003e. \u003c/p\u003e",
      "rule_id": "8048",
      "rule_language": "Java",
      "rule_name": "\"Arrays.stream\" should be used for primitive arrays",
      "rule_set": "HuaWeiJava",
      "rule_severity": "1",
      "rule_tages": "performance"
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CC.00000000",
  "error_msg": "The network is busy. Please try again later."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CC.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListTemplateRules

This API is used to query the rule list based on conditions such as the project ID and rule set ID.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `GET /v2/{{project_id}}/ruleset/{{ruleset_id}}/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ruleset_id
    required    string    path    Rule Set ID
  --types
    required    string    query    Status
    
    '1: query all; 2: enabled; 3: disabled'
  --languages
    optional    string    query    Rule Language
  --limit
    optional    integer    query    Number of records displayed on each page.
  --offset
    optional    integer    query    Pagination index, offset
  --tags
    optional    string    query    Tag to which the rule belongs
```

## Examples

1. Run `hcloud CodeArtsCheck ListTemplateRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck ListTemplateRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "ruleset_id": "value"
  },
  "query": {
    "languages": "value",
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "types": "value"
  }
}
```

```bash
hcloud CodeArtsCheck ListTemplateRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  info.[N].rule_id
    string    Rule ID
  info.[N].rule_language
    string    Rule Language
  info.[N].rule_name
    string    Rule Name
  info.[N].rule_severity
    string    Rule Problem Severity
  info.[N].rule_tages
    string    Rule Tag
  info.[N].checked
    string    Rule status. The options are as follows: 0: disabled; 1: enabled.
  info.[N].rule_config_list.[N].id
    integer    Rule Configuration ID
  info.[N].rule_config_list.[N].rule_id
    integer    Rule ID.
  info.[N].rule_config_list.[N].default_value
    string    Default Value
  info.[N].rule_config_list.[N].option_value
    string    Before acceleration
  info.[N].rule_config_list.[N].option_key
    string    Key of the current rule configuration item.
  info.[N].rule_config_list.[N].option_name
    string    Name of the current rule configuration item
  info.[N].rule_config_list.[N].template_id
    string    Rule Set ID
  info.[N].rule_config_list.[N].description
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
      "checked": "1",
      "rule_config_list": [],
      "rule_id": "1614",
      "rule_language": "cpp",
      "rule_name": "A buffer must have size of 2 integers if used as parameter of pipe().",
      "rule_severity": "1",
      "rule_tages": "cwe"
    },
    {
      "checked": "1",
      "rule_config_list": [
        {
          "default_value": "20",
          "description": "If the code complexity exceeds the threshold, the code is identified as an ultra-large cyclomatic complexity. The difference between the cyclomatic complexity statistics and the cyclomatic complexity statistics is that only the number of switches is counted, and the case and default values are not counted. This parameter is mandatory.",
          "id": 250,
          "option_key": "threshold",
          "option_name": "Adding a Threshold",
          "option_value": "10",
          "rule_id": 11707,
          "template_id": "906e7eac47dd4bde9c984f5e6f2a54e8"
        },
        {
          "default_value": "20",
          "description": "If the code complexity exceeds the threshold, the code is identified as ultra-large cyclomatic complexity. The difference between the cyclomatic complexity statistics and cyclomatic complexity statistics is that only the number of switches is counted, and the case and default values are not counted. The modified threshold must be greater than the new threshold. This parameter is optional.",
          "id": 251,
          "option_key": "threshold_modify",
          "option_name": "Modifying a threshold",
          "option_value": "30",
          "rule_id": 11707,
          "template_id": "906e7eac47dd4bde9c984f5e6f2a54e8"
        }
      ],
      "rule_id": "1611",
      "rule_language": "cpp",
      "rule_name": "A buffer must have size of 2 integers if used as parameter of pipe().",
      "rule_severity": "1",
      "rule_tages": "cwe"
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

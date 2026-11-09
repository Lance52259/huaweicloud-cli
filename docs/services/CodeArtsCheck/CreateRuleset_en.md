# CreateRuleset

Rules can be flexibly combined as required.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/ruleset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_default
    required    string    body    If there is a rule set based on, the value is 1. If there is no rule set based on, the value is 0.
  --language
    required    string    body    Rule Set Language
  --project_id
    required    string    body    Project ID
  --rule_ids
    required    string    body    ID of the newly enabled rule.
  --template_name
    required    string    body    New Rule Set Name
  --custom_attributes.[N].attribute
    optional    string    body    Indicates the configuration item attribute. severity indicates the problem severity.
  --custom_attributes.[N].rules.[N].rule_config_list.[N].default_value
    optional    string    body    Default Value
  --custom_attributes.[N].rules.[N].rule_config_list.[N].description
    optional    string    body    Description
  --custom_attributes.[N].rules.[N].rule_config_list.[N].id
    optional    integer    body    Rule Configuration ID
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_key
    optional    string    body    Key of the current rule configuration item.
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_name
    optional    string    body    Name of the current rule configuration item
  --custom_attributes.[N].rules.[N].rule_config_list.[N].option_value
    optional    string    body    Before acceleration
  --custom_attributes.[N].rules.[N].rule_config_list.[N].rule_id
    optional    integer    body    Rule ID.
  --custom_attributes.[N].rules.[N].rule_config_list.[N].template_id
    optional    string    body    Rule Set ID
  --custom_attributes.[N].rules.[N].rule_id
    optional    string    body    Rule ID.
  --custom_attributes.[N].rules.[N].value
    optional    string    body    Attribute problem level. The options are as follows: 0: critical; 1: major; 2: minor; 3: warning.
  --template_id
    optional    string    body    Rule Set ID
  --uncheck_ids
    optional    string    body    ID of the new closure rule.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsCheck CreateRuleset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CreateRuleset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_attributes": [
      {
        "attribute": "severity",
        "rules": [
          {
            "rule_config_list": [
              {
                "default_value": 20,
                "description": "If the code complexity exceeds the threshold, the code is identified as an ultra-large cyclomatic complexity. The difference between the cyclomatic complexity statistics and the cyclomatic complexity statistics is that only the number of switches is counted, and the case and default values are not counted. This parameter is mandatory.",
                "id": 251,
                "option_key": "threshold",
                "option_name": "threshold",
                "option_value": 10,
                "rule_id": 11707,
                "template_id": "99f573075fe24e769ad96c676511c823"
              }
            ],
            "rule_id": 11712,
            "value": 2
          }
        ]
      }
    ],
    "is_default": "0",
    "language": "cpp",
    "project_id": "24b97ef1e7a042fb912625b14c8e99f0",
    "rule_ids": "8139,8138",
    "template_id": "da303d80d2594faca60dbcc2e29c18aa",
    "template_name": "User-defined test",
    "uncheck_ids": "1101,1102"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsCheck CreateRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    string    Rule Set ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": "c53417a4804f45eba9c11991131c9e79"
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

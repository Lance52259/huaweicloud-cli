# CreateRuleset

Rules can be flexibly combined as required.

- Service: CodeArtsCheck (CodeArtsCheck)
- API Version: v2
- Request: `POST /v2/ruleset`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsCheck CreateRuleset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsCheck CreateRuleset --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "custom_attributes": [
      {
        "attribute": "value",
        "rules": [
          {
            "rule_config_list": [
              {
                "default_value": "value",
                "description": "value",
                "id": 1,
                "option_key": "value",
                "option_name": "value",
                "option_value": "value",
                "rule_id": 1,
                "template_id": "value"
              }
            ],
            "rule_id": "value",
            "value": "value"
          }
        ]
      }
    ],
    "is_default": "value",
    "language": "value",
    "project_id": "value",
    "rule_ids": "value",
    "template_id": "value",
    "template_name": "value",
    "uncheck_ids": "value"
  }
}
```

```bash
hcloud CodeArtsCheck CreateRuleset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

# UpdatePunishmentRule

This API is used to update a known attack source rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/punishment/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    ID of an attack penalty rule. You can obtain the rule ID by calling the ListPunishmentRules API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --block_time
    required    integer    body    **Definition**
    Blocking duration.
    **Constraints**
    The value range depends on the type of the known attack source and time unit.
    **Range**
    - short_xxx
      - SECOND  [1, 300]
    - long_xxx
      - SECOND [301, 7776000]
      - MINUTE [6, 129600]
      - HOUR [1, 2160]
      - DAY [1, 90]
      - MONTH [1, 3]
    **Default Value**
    N/A
  --category
    required    string    body    **Definition**
    Type of the known attack source.
    **Constraints**
    The password cannot be changed.
    **Range**
     - long_ip_block
     - long_cookie_block
     - long_params_block
     - long_header_block
     - short_ip_block
     - short_cookie_block
     - short_params_block
     - short_header_block
    
    **Default Value**
    N/A
  --description
    optional    string    body    Rule description.
  --time_unit
    optional    string    body    **Definition**
    Time unit, which affects the value range of blocking time.
    **Constraints**
    N/A
    **Range**
     - SECOND
     - MINUTE
     - HOUR
     - DAY
     - MONTH
    
    **Default Value**
    SECOND
```

## Examples

1. Run `hcloud WAF UpdatePunishmentRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePunishmentRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "block_time": 1,
    "category": "value",
    "description": "value",
    "time_unit": "value"
  },
  "path": {
    "policy_id": "value",
    "project_id": "value",
    "rule_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdatePunishmentRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID.
  policyid
    string    Policy ID.
  block_time
    integer    Block duration.
  time_unit
    string    Time unit
  category
    string    Type of the known attack source rule.
  description
    string    Rule description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "block_time": 1233,
  "category": "long_ip_block",
  "description": "update",
  "id": "2c3afdcc982b429da4f72ee483aece3e",
  "policyid": "2fcbcb23ef0d48d99d24d7dcff00307d",
  "time_unit": "SECOND"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

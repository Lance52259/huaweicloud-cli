# UpdateAntileakageRule

This API is used to update an information leakage prevention rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/antileakage/{{rule_id}}`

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
    ID of an information leakage prevention rule. You can obtain the rule ID by calling the ListAntileakageRules API.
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
  --category
    required    string    body    Type. The value can be **code** for response code or **sensitive** for sensitive information.
  --contents.[N]
    required    array<string>    body    Rule content. HTTP status codes: 400, 401, 402, 403, 404, 405, 500, 501, 502, 503, 504, and 507; **phone**: phone number; **id_card**: ID card number; **email**: email address.
  --url
    required    string    body    URL the rule applies to.
  --action.category
    optional    string    body    Operation type.
     - **block**: WAF blocks corresponding requests.
     - **log**: WAF only logs detected attacks.
  --description
    optional    string    body    Rule description.
```

## Examples

1. Run `hcloud WAF UpdateAntileakageRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateAntileakageRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": {
      "category": "value"
    },
    "category": "value",
    "contents": [
      {}
    ],
    "description": "value",
    "url": "value"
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
hcloud WAF UpdateAntileakageRule --cli-profile=profileName --cli-jsonInput=request.json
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
  url
    string    URL the rule applies to.
  category
    string    Category. **code**: response code; **sensitive**: sensitive information.
  contents.[N]
    array<string>    Value
  status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  description
    string    Rule description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "sensitive",
  "contents": [
    "id_card"
  ],
  "description": "demo",
  "id": "82c4f04f84fd4b2b9ba4b4ea0df8ee82",
  "policyid": "2fcbcb23ef0d48d99d24d7dcff00307d",
  "status": 1,
  "url": "/login"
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

# UpdatePolicyRuleStatus

This API is used to enable or disable a rule. For example, you can use this API to disable a precise protection rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/{{rule_type}}/{{rule_id}}/status`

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
    Rule ID. You can obtain the rule ID by calling the API for querying the protection rule list of the corresponding rule type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_type
    required    string    path    **Definition**
    Rule type.
    **Constraints**
    N/A
    **Range**
    - **cc**: CC attack protection
    - **custom**: precise protection rules
    - **whiteblackip**: blacklist and whitelist
    - **geoip**: geolocation-based protection
    - **ip-reputation**: threat intelligence
    - **antitamper**: anti-tamper events
    - **antileakage**: sensitive information leakage prevention
    - **ignore**: global protection whitelist (formerly false alarm masking)
    - **privacy**: privacy masking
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
  --status
    required    integer    body    **Definition**
    Function status, which specifies whether a function is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud WAF UpdatePolicyRuleStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePolicyRuleStatus --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "status": 1
  },
  "path": {
    "policy_id": "value",
    "project_id": "value",
    "rule_id": "value",
    "rule_type": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdatePolicyRuleStatus --cli-profile=profileName --cli-jsonInput=request.json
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
  timestamp
    integer    Time when the rule was created.
  description
    string    Rule description.
  status
    integer    **Definition**
    Function status, which specifies whether a function is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "demo",
  "id": "709bfd0d62a9410394ffa9e25eb82c36",
  "policyid": "62fd7f8c36234a4ebedabc2ce451ed45",
  "status": 0,
  "timestamp": 1650362797070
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

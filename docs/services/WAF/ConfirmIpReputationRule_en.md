# ConfirmIpReputationRule

This API is used to query threat intelligence access control rules by ID.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/ip-reputation/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Protection policy ID. You call the **ListPolicy** API and obtain the protection policy ID from the value of the **id** field in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    IP addresses in the threat intelligence rule. You can obtain it by calling the **ListIpReputationRules** API for querying the threat intelligence rule list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ConfirmIpReputationRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Rule ID, which uniquely identifies a rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policyid
    string    **Definition**
    Protection policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Rule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  timestamp
    integer    **Definition**
    Timestamp of the last rule update (in ms)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Rule description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    integer    **Definition**
    Rule status. **1**: enabled. **0**: disabled.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  type
    string    **Definition**
    Rule type, for example, **idc** indicates the data center IP intelligence type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tags.[N]
    array<string>    **Definition**
    Tag item, which is the specific intelligence identifier, for example, AliCloud.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  action.category
    string    **Definition**
    Action type, for example, **log** indicates that attacks are logged only.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "log"
  },
  "description": "",
  "id": "ip-rep-rule-001",
  "name": "Create a rule to log only requests from Alibaba Cloud data center IP addresses.",
  "policyid": "policy-ip-rep-202406",
  "status": 1,
  "tags": [
    "AliCloud",
    "PublicIDC"
  ],
  "timestamp": 1717248000000,
  "type": "idc"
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

# DeleteIpReputationRule

This API is used to delete a threat intelligence access control rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/waf/policy/{{policy_id}}/ip-reputation/{{rule_id}}`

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
    ID of the IP intelligence access control rule. You can obtain it by calling the API for querying the threat intelligence rule list.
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
```

## Examples

```bash
hcloud WAF DeleteIpReputationRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    ID of the deleted rule.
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
    Name of the deleted rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  timestamp
    integer    **Definition**
    Rule deletion timestamp (in ms).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Description of the deleted rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status
    integer    **Definition**
    Status of the rule when it is deleted. **0**: disabled or deleted.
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
  "description": "description",
  "id": "11842c5779204842bfe51c3e8b7981ca",
  "name": "name",
  "policyid": "6d392034d94c4e8a95a78c98127453b6",
  "status": 0,
  "tags": [
    "AliCloud"
  ],
  "timestamp": 1657797158022,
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

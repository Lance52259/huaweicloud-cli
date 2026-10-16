# DeletePrivacyRule

This API is used to delete a data masking rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/waf/policy/{{policy_id}}/privacy/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID, which uniquely identifies a protection policy. You can obtain the policy ID by calling the **ListPolicy** API for querying the list of protection policies.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    Privacy masking rule ID. You can obtain the rule ID by calling the API for querying the list of privacy masking rules (ListPrivacyRule).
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
hcloud WAF DeletePrivacyRule --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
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
    integer    Time the rule was created. The value is a 13-digit timestamp in ms.
  description
    string    (Optional) A description of the rule.
  status
    integer    Rule status. The value can be **0** or **1**.
    - **0**: The rule is disabled.
    - **1**: The rule is enabled.
  url
    string    URL protected by the data masking rule. The value must be in the standard URL format, for example, /admin/xxx or /admin/\*. The combination of the backslash (\) and asterisk (*) indicates the path prefix.
  category
    string    Masked field.
     - **params**: The **params** field in requests
     - **cookie**: Web visitors distinguished by cookie
     - **header**: Custom HTTP header
     - **form**: Forms
  index
    string    Masked field name. Set the field name based on the masked field. The masked field will not be displayed in logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "cookie",
  "description": "demo",
  "id": "97e4d35f375f4736a21cccfad77613eb",
  "index": "demo1",
  "policyid": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "status": 1,
  "timestamp": 1650533191385,
  "url": "/demo"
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

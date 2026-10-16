# ShowWebProtectionRule

This API is used to query a web protection rule by ID.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/web-protection-rules/{{rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    Language
    **Constraints**
    N/A
    **Range**
    - **zh-cn**: Chinese
    - **en-us**: English
    **Default Value**
    zh-cn
  --rule_id
    required    string    path    **Definition**
    ID of a basic protection rule. You can obtain it by calling the API for querying the built-in rule set list (ListWebBasicProtectionRules).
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
hcloud WAF ShowWebProtectionRule --cli-profile=profileName --project_id=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Rule ID, which uniquely identifies a web protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  cve_number
    string    **Definition**
    Associated CVE ID, which is the CVE ID of the vulnerability protected against by the rule (for example, CVE-2021-41773).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  risk_level
    integer    **Definition**
    Risk severity.
    - **1**: high risk
    - **2**: medium risk
    - **3**: low risk
    **Range**
    - 1
    - 2
    - 3
  application_type
    string    **Definition**
    Application type, which specifies the application scenario (such as web application and API interface) to which the rule applies.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  protection_type
    string    **Definition**
    Protection type, which specifies the protection category of the rule (such as SQL injection protection, XSS protection, and command injection protection).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  description
    string    **Definition**
    Description, which supplements the function and application scenario of the web protection rule.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  create_time
    integer    **Definition**
    Time (in timestamp format) when the web protection rule is enabled.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  update_time
    integer    **Definition**
    Time when the rule were updated.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  effective_time
    integer    **Definition**
    Time when the rule be effectived.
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
  "application_type": "fastjson",
  "create_time": 1728956928000,
  "cve_number": "NULL",
  "description": "Fastjson \u003c1.2.60 remote denial of service vulnerability",
  "effective_time": 0,
  "id": "000000",
  "protection_type": "vuln",
  "risk_level": 1,
  "update_time": 1782391352784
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

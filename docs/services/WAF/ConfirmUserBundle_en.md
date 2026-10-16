# ConfirmUserBundle

This API is used to obtain the specifications of WAF instances a user has purchased.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/bundle`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
hcloud WAF ConfirmUserBundle --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  type
    integer    **Definition**
    Cloud WAF package type.
    **Range**
    - **-2**: frozen
    - **-1**: none
    - **2**: standard edition for the cloud mode (yearly/monthly)
    - **3**: professional edition for the cloud mode (yearly/monthly)
    - **4**: enterprise edition for the cloud mode (yearly/monthly)
    - **7**: starter edition for the cloud mode (yearly/monthly)
    - **22**: cloud mode (pay-per-use)
  name
    string    **Definition**
    Cloud WAF package name.
    **Range**
    - **None**: none
    - **Basic**: starter edition for the cloud mode (yearly/monthly)
    - **Professional**: standard edition for the cloud mode (yearly/monthly)
    - **Enterprise**: professional edition for the cloud mode (yearly/monthly)
    - **Ultimate**: enterprise edition for the cloud mode (yearly/monthly)
    - **cloud.waf.postpaid**: cloud mode (pay-per-use)
  host
    object    **Definition**
    Domain name quota supported for the cloud mode.
    **Range**
    N/A
  premium_type
    integer    **Definition**
    Dedicated mode package type.
    **Range**
    - **-2**: frozen
    - **-1**: none
    - **12**: WI-100 for the dedicated mode
    - **13**: WI-500 for the dedicated mode
  premium_name
    string    **Definition**
    Dedicated mode package name.
    **Range**
    - **None**: none
    - **Instance.professional**: WI-100 for the dedicated mode
    - **Instance.enterprise**: WI-500 for the dedicated mode
  premium_host
    object    **Definition**
    Domain name quota supported for a dedicated instance.
    **Range**
    N/A
  options
    object    **Definition**
    Supported policies.
    **Range**
    N/A
  rule
    object    **Definition**
    Quotas of supported rules.
    **Range**
    N/A
  upgrade
    object    **Definition**
    Rules supported by different editions.
    **Range**
    N/A
  feature
    object    **Definition**
    Supported features.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "feature": {
    "api_integration": false,
    "https_decryption": true,
    "log_analysis": true,
    "threat_intelligence": true
  },
  "host": {
    "available_quota": 38,
    "expire_time": 1749609600000,
    "total_quota": 50,
    "used_quota": 12
  },
  "name": "Professional",
  "options": {
    "bot_manager": true,
    "cc_defense": true,
    "data_leakage_prevention": false,
    "web_protection": true
  },
  "premium_host": {
    "available_quota": 0,
    "total_quota": 0,
    "used_quota": 0
  },
  "premium_name": "None",
  "premium_type": -1,
  "rule": {
    "custom_rule_quota": 100,
    "used_custom_rule": 35,
    "used_white_black_ip_rule": 18,
    "white_black_ip_rule_quota": 50
  },
  "type": 3,
  "upgrade": {
    "basic_support_rules": [
      "SQL injection protection",
      "XSS Protection",
      "Path traversal protection"
    ],
    "enterprise_support_rules": [
      "Full rule set",
      "AI anomaly detection",
      "Customized vulnerability protection"
    ],
    "professional_support_rules": [
      "Basic Rule Set",
      "Command injection prevention",
      "Sensitive File Access Protection"
    ]
  }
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

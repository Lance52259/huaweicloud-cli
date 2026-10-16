# UpdateIgnoreRuleHitNum

This API is used to reset the rule hits of the global protection whitelist (formerly false alarm masking rule) to zero.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/policy/{{policy_id}}/ignore/{{rule_id}}/recount`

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
    ID of a false alarm masking rule. You can obtain the rule ID from the **id** field in the response body of the API for querying false alarm masking rules (**ListIgnoreRule**).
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
hcloud WAF UpdateIgnoreRuleHitNum --cli-profile=profileName --project_id=value --policy_id=value --rule_id=value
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
    integer    Timestamp the rule is created.
  description
    string    Rule description.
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
  url
    string    The path in the false alarm masking rule. This parameter is available only when **mode** is set to **0**.
  rule
    string    Type or ID of the rule to be masked.
  mode
    integer    Version number. The value can be **0** or **1**. **0**: indicates the old version V1. **1** indicates the new version V2. When the value of **mode** is **0**, the **conditions** field does not exist, but the **url** and **url_logic** fields exist. When the value of **mode** is **1**, the **url** and **url_logic** fields do not exist, but the **conditions** field exists.
  url_logic
    string    URL match logic
  conditions.[N].category
    string    Field type. The value can be **ip**, **url**, **params**, **cookie**, or **header**.
  conditions.[N].contents.[N]
    array<string>    Content. The array length must be 1. The content format varies depending on field types. For example, if the field type is ip, the value must be an IP address or IP address range. If the field type is url, the value must be a URL in standard format. If the field type is params, cookie, or header, the content format is not limited.
  conditions.[N].logic_operation
    string    Matching logics. The matching logic varies depending on field types. If the field type is ip, equal and not_equal are supported. If the field type is **url**, **header**, **params**, or **cookie**, **equal**, **not_equal**, **contain**, **not_contain**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **regular_match**, and **regular_not_match** are supported.
  conditions.[N].check_all_indexes_logic
    integer    If the field type is **url** or **ip**, the **check_all_indexes_logic** field does not exist. In other cases, the value **1** indicates that all subfields will be checked, the value **2** indicates that any subfield will be checked, and the value**null** indicates that custom subfields will be used.
  conditions.[N].index
    string    If the field type is **ip** and the subfield is the client IP address, the **index** parameter does not exist. If the subfield type is **X-Forwarded-For**, the value is **x-forwarded-for**. If the field type is **params**, **header**, or **cookie**, and the subfield is user-defined, the value of **index** is the user-defined subfield.
  advanced.index
    string    Field type. The following field types are supported: params, cookie, header, body, and multipart.
     - If you select **params**, **cookie**, or **header**, you can select **All** or configure subfields you need.
     - If you select **body** or **multipart**, you can select **All**.
  advanced.contents.[N]
    array<string>    Subfield of the specified field type. The default value is **all**.
  domain.[N]
    array<string>    Protected domain name or website
  update_time
    integer    Time when the rule was last updated.
  clear_time
    integer    Last time when the hit count was manually reset to zero.
  hit_num
    integer    Number of rule hits.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "advanced": {
    "contents": [],
    "index": "params"
  },
  "clear_time": 1679106005786,
  "conditions": [
    {
      "category": "url",
      "contents": [
        "/test"
      ],
      "logic_operation": "contain"
    }
  ],
  "description": "",
  "domain": [],
  "hit_num": 0,
  "id": "16e81d9a9e0244359204d7f00326ee4f",
  "mode": 1,
  "policyid": "0681f69f94ac408e9688373e45a61fdb",
  "rule": "webshell;vuln",
  "status": 1,
  "timestamp": 1679106005786,
  "update_time": 1679106005786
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

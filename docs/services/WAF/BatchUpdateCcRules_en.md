# BatchUpdateCcRules

This API is used to batch modify CC attack protection rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/cc/batch-update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --action.category
    required    string    body    Action type:
     - **captcha**: Verification code. WAF requires visitors to enter a correct verification code to continue their access to the requested page on your website.
     - **block**: WAF blocks detected attacks.
     - **log**: WAF only logs detected attacks.
     - **dynamic_block**: Requests that trigger the rule are blocked based on the allowable frequency you configure after the first rate limit period is over. Note: **dynamic_block** can be set only when the advanced mode is used in CC attack protection rules.
  --conditions.[N].category
    required    string    body    **Definition**
    Field type.
    **Constraints**
    N/A
    **Range**
     - **url**
     - **ip**
     - **ipv6**
     - **asn**
     - **params**
     - **cookie**
     - **referer**
     - **user-agent**
     - **header**
     - **response_code**
     - **response_header**
     - **response_body**
     - request_body
     - method
     - tls_fingerprint
     - tls_ja3_fingerprint
    **Default Value**
    N/A
  --conditions.[N].logic_operation
    required    string    body    Condition matching logic.
     - If the field type category is url, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, or **len_not_equal**.
     - If the field type category is **ip** or **ipv6**, the matching logic can be **equal**, **not_equal**, **equal_any**, or **not_equal_all**.
     - If the field type category is **params**, **cookie**, or **header**, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, **len_not_equal**, **num_greater**, **num_less**, **num_equal**, **num_not_equal**, **exist**, or **not_exist**.
  --limit_num
    required    integer    body    Rate limiting frequency. **Range**: 1 to 2,147,483,647 requests.
  --limit_period
    required    integer    body    Rate limiting period, in seconds. **Range**: 1 to 3,600.
  --mode
    required    integer    body    CC rule protection mode, which corresponds to the mode on the console. Currently, only the advanced CC rule protection mode can be created.
     - **0**: Standard. Only the protection path of a domain name can be restricted.
     - **1**: Advanced. The path, IP address, cookie, header, and params fields can all be restricted.
  --policy_rule_ids.[N].policy_id
    required    string    body    **Definition**
    Policy ID, which uniquely identifies a protection policy. You can obtain the policy ID by calling the **ListPolicy** API for querying the list of protection policies.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --policy_rule_ids.[N].rule_ids.[N]
    required    array<string>    body    **Definition**
    Rule ID array, including the ID of a single CC rule in the current protection policy. You can obtain the CC rule ID by calling the API for querying the list of CC protection rules (ListCcRules).
    **Constraints**
    ID of a single rule.
    **Range**
    N/A
    **Default Value**
    N/A
  --tag_type
    required    string    body    **Definition**
    Rate limiting mode. It specifies the way to identify an individual web visitor.
    **Constraints**
    N/A
    **Range**
     - **ip**: IP-based rate limiting. Website visitors are identified by their IP addresses.
     - **cookie**: Cookie-based rate limiting. Website visitors are identified by the key value of their cookies.
     - **header**: Header-based rate limiting. Website visitors are identified by their headers.
     - **other**: Referer-based rate limiting. Website visitors are identified by the Referer field (user-defined request source).
    - **policy**: rule-based rate limiting
    - **domain**: domain name-based rate limiting
    - **url**: URL rate limiting
    **Default Value**
    N/A
  --action.detail.response.content
    optional    string    body    Content of the protected page.
  --action.detail.response.content_type
    optional    string    body    **Definition**
    Content type.
    **Constraints**
    N/A
    **Range**
     - text/html
     - text/xml
     - application/json
    **Default Value**
    N/A
  --cc_priority
    optional    integer    body    Priority of a rule. A smaller value indicates a higher priority. If two rules are assigned with the same priority, the rule added earlier is applied first. Value range: 0 to 65,535
    This field takes effect only in non-edge security scenarios.
  --conditions.[N].contents.[N]
    optional    array<string>    body    Content for the matching logic in the condition list. This parameter is mandatory when the value of **logic_operation** does not end with **any** or **all**.
  --conditions.[N].index
    optional    string    body    Subfield. If **category** is set to **params**, **cookie**, or **header**, this parameter is mandatory. Set this parameter based on the site requirements.
  --conditions.[N].value_list_id
    optional    string    body    ID of the reference table. This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. Note that the reference table type must be consistent with the **category** type.
  --description
    optional    string    body    Rule description.
  --domain_aggregation
    optional    boolean    body    Whether to enable domain name aggregation statistics.
  --lock_time
    optional    integer    body    Block duration, in seconds. **Range**: 0 to 65,535. The period within which access is blocked. An error page is displayed during this period.
  --name
    optional    string    body    Rule name.
  --priority
    optional    integer    body    Priority of a rule. A smaller value indicates a higher priority. If two rules are assigned with the same priority, the rule added earlier is applied first. Value range: 1 to 100.
    This field takes effect only in edge security scenarios.
  --region_aggregation
    optional    boolean    body    Whether to enable global counting.
  --tag_condition.category
    optional    string    body    User identifier field. The value is fixed at **referer**.
  --tag_condition.contents.[N]
    optional    array<string>    body    User identifier field content.
  --tag_index
    optional    string    body    User identifier. This parameter is required when the rate limiting mode is cookie- or header-based rate limiting.
    - If **cookie** is selected, you need to configure an attribute variable name in the cookie that can uniquely identify a web visitor based on your website requirements. This field does not support regular expressions. Only complete matches are supported. For example, if a website uses the **name** field in the cookie to uniquely identify a website visitor, select **name**.
     - If **header** is selected, you need to configure the HTTP header that can identify web visitors based on your website requirements.
  --unlock_num
    optional    integer    body    Allowable frequency. The value ranges from 0 to 2,147,483,647 requests. This parameter is mandatory only when the protective action is set to **dynamic_block**.
  --url
    optional    string    body    Domain name path to be protected. This parameter is mandatory when the CC attack protection rule is in standard mode (the value of **mode** is **0**).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchUpdateCcRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchUpdateCcRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "captcha",
      "detail": {
        "response": {
          "content": "string",
          "content_type": "application/json"
        }
      }
    },
    "cc_priority": 0,
    "conditions": [
      {
        "category": "url",
        "contents": [
          {}
        ],
        "index": "string",
        "logic_operation": "string",
        "value_list_id": "string"
      }
    ],
    "description": "string",
    "domain_aggregation": true,
    "limit_num": 0,
    "limit_period": 0,
    "lock_time": 0,
    "mode": 0,
    "name": "string",
    "policy_rule_ids": [
      {
        "policy_id": "string",
        "rule_ids": [
          {}
        ]
      }
    ],
    "priority": 0,
    "region_aggregation": true,
    "tag_condition": {
      "category": "string",
      "contents": [
        {}
      ]
    },
    "tag_index": "string",
    "tag_type": "ip",
    "unlock_num": 0,
    "url": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchUpdateCcRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policy_rule_ids.[N].policy_id
    string    **Definition**
    Policy ID, which uniquely identifies a protection policy.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  policy_rule_ids.[N].rule_ids.[N]
    array<string>    **Definition**
    Rule ID array. IDs of rules in the current protection policy are returned.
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
  "policy_rule_ids": [
    {
      "policy_id": "4a34899ab17a4811a6da57742f69135a",
      "rule_ids": [
        "ed37d85a925d469bb01986d06291d15f"
      ]
    }
  ]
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

# ListCcRules

This API is used to query the list of CC attack protection rules.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy/{{policy_id}}/cc`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --category
    optional    string    query    **Definition**
    Protective action.
    **Range**
    - **block**: WAF blocks requests that trigger the rate limit set in the rule.
    - **log**: WAF logs requests that trigger the rate limit set in the rule but does not block them.
    - **captcha**: If the request exceeds the rate limit you configure, a verification code is displayed for human-machine verification. The request will not be allowed unless the verification is successful. Currently, verification code supports English.
    - **dynamic_block**: Requests that trigger the rule are blocked based on the allowable frequency you configure after the first rate limit period is over.
    - **advanced_captcha**: If your website visitor triggers the rate limit you set, CAPTCHA verification is required.
    - **js_challenge**: requires the client to execute or verify a script to validate its identity.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be returned. This parameter is used together with **offset**. If **offset** is not set, **limit** is invalid.
    **Constraints**
    N/A
    **Range**
    [1, 65535]
    **Default Value**
    10
  --name
    optional    string    query    Rule name.
  --offset
    optional    integer    query    **Definition**
    Offset. The records after this offset will be queried. This parameter is used together with **limit**.
    **Constraints**
    N/A
    **Range**
    [0, 65535]
    **Default Value**
    N/A
  --page
    optional    integer    query    **Definition**
    Current page number. This parameter is used together with **pagesize**.
    **Constraints**
    N/A
    **Range**
    [1, RecordCount/pagesize]
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of records displayed on each page. This parameter is used together with **page**.
    **Constraints**
    N/A
    **Range**
    [0, 2147483647]
    **Default Value**
    1000
  --status
    optional    integer    query    Rule status. **1**: enabled. **0**: disabled.
  --tag_type
    optional    string    query    **Definition**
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListCcRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListCcRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "page": 1,
    "pagesize": 1,
    "status": 1,
    "tag_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListCcRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of rules in the policy
  items.[N].policyname
    string    **Definition**
              Policy Name.
              **Constraints**
              N/A
              **Range**
              N/A
              **Default Value**
              N/A
  items.[N].priority
    integer    Priority of a rule. A smaller value indicates a higher priority. If two rules are assigned with the same priority, the rule added earlier is applied first. Value range: 1 to 100.
    This field takes effect only in edge security scenarios.
  items.[N].cc_priority
    integer    Priority of a rule. A smaller value indicates a higher priority. If two rules are assigned with the same priority, the rule added earlier is applied first. Value range: 0 to 65,535
    This field takes effect only in non-edge security scenarios.
  items.[N].name
    string    Rule name.
  items.[N].id
    string    Rule ID.
  items.[N].policyid
    string    Policy ID.
  items.[N].url
    string    When **mode** is set to **0**, a value will be returned for this parameter. URL to which the rule applies, excluding the domain name.
  items.[N].prefix
    boolean    Whether the path uses prefix mode. If the protected URL ends with an asterisk (*), the prefix mode is used. When **mode** is set to **0**, a value will be returned for this parameter.
  items.[N].mode
    integer    CC rule protection mode, which corresponds to the mode on the console. Currently, only the advanced CC rule protection mode can be created.
     - **0**: Standard. Only the protection path of a domain name can be restricted.
     - **1**: Advanced. The path, IP address, cookie, header, and params fields can all be restricted.
  items.[N].status
    integer    **Definition**
    Rule status, which is used to specify whether a rule is enabled or disabled.
    **Constraints**
    N/A
    **Range**
     - **0**: disabled
     - **1**: enabled
    **Default Value**
    N/A
  items.[N].conditions.[N].category
    string    **Definition**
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
  items.[N].conditions.[N].logic_operation
    string    Condition matching logic.
     - If the field type category is url, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, or **len_not_equal**.
     - If the field type category is **ip** or **ipv6**, the matching logic can be **equal**, **not_equal**, **equal_any**, or **not_equal_all**.
     - If the field type category is **params**, **cookie**, or **header**, the matching logic can be **contain**, **not_contain**, **equal**, **not_equal**, **prefix**, **not_prefix**, **suffix**, **not_suffix**, **contain_any**, **not_contain_all**, **equal_any**, **not_equal_all**, **equal_any**, **not_equal_all**, **prefix_any**, **not_prefix_all**, **suffix_any**, **not_suffix_all**, **len_greater**, **len_less**, **len_equal**, **len_not_equal**, **num_greater**, **num_less**, **num_equal**, **num_not_equal**, **exist**, or **not_exist**.
  items.[N].conditions.[N].contents.[N]
    array<string>    Content for the matching logic in the condition list. This parameter is mandatory when the value of **logic_operation** does not end with **any** or **all**.
  items.[N].conditions.[N].value_list_id
    string    ID of the reference table. This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. Note that the reference table type must be consistent with the **category** type.
  items.[N].conditions.[N].index
    string    Subfield. If **category** is set to **params**, **cookie**, or **header**, this parameter is mandatory. Set this parameter based on the site requirements.
  items.[N].action.category
    string    Action type:
     - **captcha**: Verification code. WAF requires visitors to enter a correct verification code to continue their access to the requested page on your website.
     - **block**: WAF blocks requests hit rules in the policy.
     - **log**: WAF only logs detected attacks.
     - **dynamic_block**: Requests that trigger the rule are blocked based on the allowable frequency you configure after the first rate limit period is over. Note: **dynamic_block** can be set only when the advanced mode is used in CC attack protection rules.
  items.[N].action.detail.response.content_type
    string    **Definition**
    Content type.
    **Constraints**
    N/A
    **Range**
     - text/html
     - text/xml
     - application/json
    **Default Value**
    N/A
  items.[N].action.detail.response.content
    string    Block page content.
  items.[N].tag_type
    string    **Definition**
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
  items.[N].tag_index
    string    User identifier. This parameter is required when the rate limiting mode is cookie- or header-based rate limiting.
    - If **cookie** is selected, you need to configure an attribute variable name in the cookie that can uniquely identify a web visitor based on your website requirements. This field does not support regular expressions. Only complete matches are supported. For example, if a website uses the **name** field in the cookie to uniquely identify a website visitor, select **name**.
     - If **header** is selected, you need to configure the HTTP header that can identify web visitors based on your website requirements.
  items.[N].tag_condition.category
    string    User identifier field. The value is fixed at **referer**.
  items.[N].tag_condition.contents.[N]
    array<string>    User identifier field content.
  items.[N].limit_num
    integer    Rate limiting frequency. **Range**: 1 to 2,147,483,647 requests.
  items.[N].limit_period
    integer    Rate limiting period, in seconds. **Range**: 1 to 3,600.
  items.[N].unlock_num
    integer    Allowable frequency. The value ranges from 0 to 2,147,483,647 requests. This parameter is mandatory only when the protective action is set to **dynamic_block**.
  items.[N].lock_time
    integer    Block duration, in seconds. **Range**: 0 to 65,535. The period within which access is blocked. An error page is displayed during this period.
  items.[N].domain_aggregation
    boolean    Whether to enable domain name aggregation statistics.
  items.[N].region_aggregation
    boolean    Whether to enable global counting.
  items.[N].description
    string    Rule description.
  items.[N].total_num
    integer    This parameter is reserved for future function expansion. You can ignore it currently.
  items.[N].unaggregation
    boolean    This parameter is reserved for future function expansion. You can ignore it currently.
  items.[N].aging_time
    integer    Rule aging time. This parameter is reserved for future function expansion. You can ignore it currently.
  items.[N].producer
    integer    Object for creating a rule. This parameter is reserved for future function expansion. Ignore it currently.
  items.[N].timestamp
    integer    Timestamp when the rule was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": {
        "category": "captcha"
      },
      "aging_time": 0,
      "cc_priority": 1,
      "conditions": [
        {
          "category": "url",
          "contents": [
            "/url"
          ],
          "logic_operation": "contain"
        }
      ],
      "description": "",
      "domain_aggregation": false,
      "id": "f88c5eabff9b4ff9ba6e7dd8e38128ba",
      "limit_num": 10,
      "limit_period": 60,
      "lock_time": 0,
      "mode": 1,
      "name": "test",
      "policyid": "d471eef691684f1c8d7784532fd8f4bd",
      "policyname": "demo",
      "priority": 1,
      "producer": 1,
      "region_aggregation": false,
      "status": 1,
      "tag_type": "ip",
      "timestamp": 1678873040603,
      "total_num": 0,
      "unaggregation": false
    }
  ],
  "total": 1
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

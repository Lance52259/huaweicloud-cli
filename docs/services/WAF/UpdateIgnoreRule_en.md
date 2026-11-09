# UpdateIgnoreRule

This API is used to update a global protection whitelist (formerly false alarm masking) rule.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/policy/{{policy_id}}/ignore/{{rule_id}}`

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
  --conditions.[N].category
    required    string    body    **Definition**
    Field type.
    **Constraints**
    N/A
    **Range**
    - **url**: path.
    - **custom_geoip**: geolocation of the client IP address.
    - **robot**: known feature crawler.
    - user-agent: User Agent
    - ip: IPv4
    - ipv6: IPv6
    - params: Params
    - cookie: Cookie
    - referer: Referer
    - header: Header
    - method: Method
    - request_line: Request Line
    - request: Request
    - protocol: Protocol
    - request_body: Request Body
    
    **Default Value**
    N/A
  --conditions.[N].logic_operation
    required    string    body    **Definition**
    Matching Logic
    **Constraints**
    The matching logic varies depending on field types.
    **Range**
    - **url**/**user-agent**/**referer**:
      - **contain_any**: Include any value.
      - **not_contain_all**: Exclude any value.
      - **equal_any**: Equal to any value.
      - **not_equal_all**: Not equal to any value.
      - **prefix_any**: Prefix matches any value.
      - **not_prefix_all**: Prefix does not match any of them.
      - **suffix_any**: Suffix matches any value.
      - **not_suffix_all**: Suffix does not match any of them.
      - **contain**: Contain the content.
      - **not_contain**: Do not contain the content.
      - **equal**: Equal to.
      - **not_equal**: Do not equal to.
      - **prefix**: Match the prefix.
      - **not_prefix**: Do not match the prefix.
      - **suffix**: Match the suffix.
      - **not_suffix**: Do not match the suffix.
      - **len_equal**: Length equal to.
      - **len_not_equal**: Length not equal to.
      - **len_greater**: Length greater than.
      - **len_less**: Length less than.
      - **len_greater_equal**: Length greater than or equal to.
      - **len_less_equal**: Length less than or equal to.
     - **regular_match**: Match the regular expression.
     - **regular_not_match**: Do not match the regular expression.
    - **custom_geoip**:
      - **belong**: Belong to.
      - **not_belong**: Do not belong to.
    - **robot**:
      - **match**: Match the content.
      - **not_match**: Do not match the content.
    - **ip**/**ipv6**:
      - **equal_any**: Equal to any value.
      - **not_equal_all**: Not equal to any value.
      - **equal**: Equal to.
      - **not_equal**: Do not equal to.
    - **params**/**cookie**/**header**:
      - **contain_any**: Include any value.
      - **not_contain_all**: Exclude any value.
      - **equal_any**: Equal to any value.
      - **not_equal_all**: Not equal to any value.
      - **prefix_any**: Prefix matches any value.
      - **not_prefix_all**: Prefix does not match any of them.
      - **suffix_any**: Suffix matches any value.
      - **not_suffix_all**: Suffix does not match any of them.
      - **contain**: Contain the content.
      - **not_contain**: Do not contain the content.
      - **equal**: Equal to.
      - **not_equal**: Do not equal to.
      - **prefix**: Match the prefix.
      - **not_prefix**: Do not match the prefix.
      - **suffix**: Match the suffix.
      - **not_suffix**: Do not match the suffix.
      - **len_equal**: Length equal to.
      - **len_not_equal**: Length not equal to.
      - **len_greater**: Length greater than.
      - **len_less**: Length less than.
      - **len_greater_equal**: Length greater than or equal to.
      - **len_less_equal**: Length less than or equal to.
      - **num_equal**: The number equals to.
      - **num_not_equal**: The number does not equal to.
      - **num_greater**: The number is greater than.
      - **num_less**: The number is less than.
      - **exist**: The content exists.
      - **not_exist**: The content does not exist.
     - **regular_match**: Match the regular expression.
     - **regular_not_match**: Do not match the regular expression.
    - method/protocol:
      - **equal**: Equal to.
      - **not_equal**: Do not equal to.
    - request_line:
      - **len_equal**: Length equal to.
      - **len_not_equal**: Length not equal to.
      - **len_greater**: Length greater than.
      - **len_less**: Length less than.
      - **len_greater_equal**: Length greater than or equal to.
      - **len_less_equal**: Length less than or equal to.
    - request:
      - **len_equal**: Length equal to.
      - **len_not_equal**: Length not equal to.
      - **len_greater**: Length greater than.
      - **len_less**: Length less than.
      - **len_greater_equal**: Length greater than or equal to.
      - **len_less_equal**: Length less than or equal to.
     - **regular_match**: Match the regular expression.
     - **regular_not_match**: Do not match the regular expression.
    - request_body:
      - **contain**: Contain the content.
      - **contain_any**: Include any value.
      - **not_contain**: Do not contain the content.
      - **not_contain_all**: Exclude any value.
     - **regular_match**: Match the regular expression.
     - **regular_not_match**: Do not match the regular expression.
    
    **Default Value**
    N/A
  --domain.[N]
    required    array<string>    body    Domain name or website to be protected. If the array length is **0**, the rule takes effect for all domain names or websites.
  --mode
    required    integer    body    The value is fixed at **1**, indicating v2 false alarm masking rules. v1 is used only for compatibility with earlier versions, and false alarm rules cannot be created in v1.
  --rule
    required    string    body    **Definition**
    Rule to be masked.
    **Constraints**
    The options vary depending on the value of unchecked modules.
    **Range**
    Ignore WAF Protection
    - **bypass**: all modules
    - The basic web protection modules can be classified based on:
      - **ID**: built-in rule ID. You can obtain the ID through the ListWebBasicProtectionRules API. Separate multiple IDs with semicolons (;). Example: "000000;111111"
      - **Type**: Separate multiple types with semicolons (;). Example: "xss;webshell"
        - **xss**: XSS attacks
        - **webshell**: website Trojans
        - **vuln**: other types of attacks
        - **sqli**: SQL injections
        - **robot**: malicious crawlers
        - **rfi**: remote file inclusion attacks
        - **lfi**: local file inclusion attacks
        - **cmdi**: command injections
      - All built-in rules
    - **illegal**: illegal request
    **Default Value**
    N/A
  --advanced.contents.[N]
    optional    array<string>    body    Subfield of the specified field type. The default value is **all**.
  --advanced.index
    optional    string    body    Field type. The following field types are supported: params, cookie, header, body, and multipart.
     - If you select **params**, **cookie**, or **header**, you can select **All** or configure subfields you need.
     - If you select **body** or **multipart**, you can select **All**.
  --conditions.[N].check_all_indexes_logic
    optional    integer    body    **Definition**
    This parameter is transferred when all or any subfields need to be checked.
    **Constraints**
    This parameter is supported only when **category** is set to **params**, **cookie**, or **header**.
    **Range**
    - 1: all subfields
    - 2: any subfield
    
    **Default Value**
    N/A
  --conditions.[N].contents.[N]
    optional    array<string>    body    **Definition**
    Content for the matching logic in the condition list.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** does not end with **any** or **all**.
    **Range**
    The value contains 1 to 4096 characters.
    The content format varies according to the **category** and **logic_operation** parameters.
    - **logic_operation** (numeric comparison type): The value is a number.
    - **url**: URL format. Only one matching content is supported.
    - **custom_geoip**: Country or region to which the client IP address belongs. Use vertical bars (|) to separate multiple locations, for example, **BJ|SH**.
    - **robot**: List of known crawlers. You can select multiple crawlers.
      - **crawler_engine**: Search engine.
      - **crawler_scanner**: Scanner.
      - **crawler_script**: script tool.
      - **crawler_other**: Other crawlers.
    - **ip**: IPv4
    - **ipv6**: IPv6 address
    - **referer**: For example, http://test.com.
    - **params**: Do not include ampersands (&).
    - **user-agent**/**cookie**/**header**/**request_body**: No restriction.
    - **method**: The method supported by the HTTP protocol. The letters are in uppercase.
    - **protocol**:
      - **http**
      - **https**
    
    **Default Value**
    N/A
  --conditions.[N].index
    optional    string    body    **Definition**
    Subfield.
    **Constraints**
    The value varies with the field type.
    **Range**
    - **custom_geoip**:
      - **v4**: IPv4
      - **v6**: IPv6
      - **any**: IPv4 or IPv6
    - **ip**/**ipv6**:
      - **null**: client IP address
      - **x-forwarded-for**: IP address recorded in the **X-Forwarded-For** of the request header
      - **$remote_addr**: TCP connection IP address
      - **$remote_sockaddr**: Layer 3 source IP address
    - **params**/**cookie**/**header**:
      - If **check_all_indexes_logic** is **null**, the subfield name can be customized.
      - If **check_all_indexes_logic** is not **null**, the value must be **null**.
    - Other field types are not supported. The default value is **null**.
    
    **Default Value**
    N/A
  --conditions.[N].value_list_id
    optional    string    body    **Definition**
    ID of the referenced table.
    **Constraints**
    This parameter is mandatory when the value of **logic_operation** ends with **any** or **all**. The type of the referenced table must be the same as that of **category**.
    **Range**
    Obtain the referenced table ID through the ListValueList API.
    
    **Default Value**
    N/A
  --description
    optional    string    body    Description of a masking rule
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateIgnoreRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateIgnoreRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "advanced": {
      "contents": [
        {}
      ],
      "index": "string"
    },
    "conditions": [
      {
        "category": "url",
        "check_all_indexes_logic": 0,
        "contents": [
          {}
        ],
        "index": "string",
        "logic_operation": "len_equal",
        "value_list_id": "string"
      }
    ],
    "description": "string",
    "domain": [
      {}
    ],
    "mode": 0,
    "rule": "string"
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "id": "16e81d9a9e0244359204d7f00326ee4f",
  "mode": 1,
  "policyid": "0681f69f94ac408e9688373e45a61fdb",
  "rule": "webshell;vuln",
  "status": 1,
  "timestamp": 1679106005786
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

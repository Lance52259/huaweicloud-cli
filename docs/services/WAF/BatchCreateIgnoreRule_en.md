# BatchCreateIgnoreRule

This API is used to add a global protection whitelist rule to multiple policies at once.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/rule/ignore`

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
  --policyids
    optional    string    query    **Definition**
    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
    required    array<string>    body    Domain names or websites to be protected. If the array length is **0**, the rule takes effect for all domain names or websites. If Cloud Mode - Load balancer access is used for the domain name, set this parameter in the format of <domain name>:\<id>, for example, www.example.com:b061fb5b-8ea0-4357-b0f4-cb6178ab378a. If all listeners of the load balancer bound to the domain name are protected by WAF, set this parameter to the load balancer ID. Otherwise, set this parameter to the listener ID. To query the load balancer ID bound to the domain name, use the ShowPremiumHost API. To query the listener ID, check the API documentation of ELB in the help center.
  --mode
    required    integer    body    Version of the false alarm masking rule. The value is fixed at **1**, indicating the v2 version. v1 is only compatible with earlier versions where a rule cannot be created.
  --policy_ids.[N]
    required    array<string>    body    **Definition**
    IDs of policies to which rules are added. Obtain the policy ID by calling the **ListPolicy** API. Policies are separated by commas (,).
    **Constraints**
    Cannot be empty.
    **Range**
    N/A
    **Default Value**
    N/A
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
    optional    string    body    Rule description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF BatchCreateIgnoreRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF BatchCreateIgnoreRule --skeleton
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
    "policy_ids": [
      {}
    ],
    "rule": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "policyids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF BatchCreateIgnoreRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Rule ID
  policyid
    string    Policy ID
  timestamp
    integer    Timestamp the rule was created.
  description
    string    Rule Description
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
  rule
    string    Type or ID of the rule to be masked.
  mode
    integer    The value is fixed at **1**, indicating v2 false alarm masking rules are used. v1 is used only for compatibility with earlier versions, and false alarm rules cannot be created in v1.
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
  multiCondition
    boolean    multiCondition
  producer
    integer    Reference table source: 1 represents user creation, other values represent automatic generation by modulleX.
  advanced.index
    string    Field type. The following field types are supported: params, cookie, header, body, and multipart.
     - If you select **params**, **cookie**, or **header**, you can select **All** or configure subfields you need.
     - If you select **body** or **multipart**, you can select **All**.
  advanced.contents.[N]
    array<string>    Subfield of the specified field type. The default value is **all**.
  domain.[N]
    array<string>    Protected domain name or website
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"id\":\"b467ec81836e4e9391102ad5e5949bb9\",\n  \"policyid\":\"c467ec81836e4e9391102ad5e5949bb9\",\n  \"description\": \"ss\",\n  \"rule\": \"1618\",\n  \"status\":1,\n  \"mode\": 1,\n  \"conditions\": [\n    {\n      \"category\": \"url\",\n      \"contents\": [\n        \"dd\"\n      ],\n      \"logic_operation\": \"contain\"\n    }\n  ],\n  \"producer\": 1,\n  \"multiCondition\": false,\n  \"domain\": [\n    \"www.aaa.com\"\n  ],\n  \"advanced\": {\n    \"index\": \"params\",\n    \"contents\": [\n      \"sss\"\n    ]\n  },\n  \"timestamp\": 1782803324297,\n}"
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

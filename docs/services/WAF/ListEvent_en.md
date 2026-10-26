# ListEvent

This API is used to query the attack event list. Currently, this API does not support query of all protection events. The **pagesize** parameter cannot be set to **-1**. The larger the data volume, the larger the memory consumption. A maximum of 10,000 data records can be queried. For example, if the number of data records in a user-defined period exceeds 10,000, the data whose page is 101 (or **pagesize** is greater than 100) cannot be queried. You need to adjust the time range to a longer period and then query the data.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/event`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    Language of the geographical location to which the client IP address belongs. The default value is **en-us**.
    **Constraints**
    N/A
    **Range**
    - **zh-cn**: Chinese
    - **en-us**: English
    **Default Value**
    en-us
  --actions
    optional    array<string>    query    **Definition**
    Protection action list.
    **Constraints**
    N/A
    **Range**
     - **block**: WAF blocks attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
     - **captcha**: A verification code is required.
     - **cache**: Does not match
     - **mask**: Filter
     - **js_challenge**: JavaScript challenge
     - **advanced_captcha**: Advanced CAPTCHA verification
     - **abort_response**: Stop response
     - **desensitize**: Desensitize
    **Default Value**
    N/A
  --attacks
    optional    array<string>    query    **Definition**
    Attack type.
    **Constraints**
    N/A
    **Range**
    - **xss**: XSS attacks
    - **botm**: BOT attack
    - **webshell**: website Trojans
    - **vuln**: other vulnerability exploits
    - **sqli**: SQL injections
    - **robot**: malicious crawlers
    - **rfi**: remote file inclusion attacks
    - **rce**: remote code execution
    - **ptr**: directory traversal attacks
    - **lfi**: local file inclusion attacks
    - **antileakage**: website information leakage
    - **iprank**: IP reputation database
    - **custom_whiteblackip**: IP address blacklist and whitelist
    - **custom_whiteip**: whitelist
    - **custom_blackip**: blacklist
    - **custom_robot**: scanner crawler
    - **custom_geoip**: geographic access control
    - **custom_idc_ip**: IDC intelligence
    - **custom_custom**: precise protection
    - **cmdi**: command injections
    - **cc**: CC attacks
    - **antitamper**: web tamper protection
    - **anticrawler**: anti-crawler
    - **third_bot_river**: third-party anti-crawler
    - **antiscan_high_freq_scan**: blocking of high-frequency scanning
    - **antiscan_dir_traversal**: directory traversal protection
    - **illegal**: unauthorized requests
    - **followed_action**: attacks that hit a known attack source rule
    - **advanced_bot**: BOT management
    - **llm_prompt_injection**: prompt injections
    - **llm_prompt_sensitive**: prompt violations
    - **llm_response_sensitive**: response violations
    **Default Value**
    N/A
  --domain
    optional    string    query    **Definition**
    Domain name. Fuzzy search is supported.
    **Constraints**
    The **domain** and **ndomain** parameters cannot be queried at the same time. If both of them are specified, the **domain** parameter prevails.
    **Range**
    N/A
    **Default Value**
    N/A
  --domains
    optional    array<string>    query    **Definition**
    Domain name list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
  --from
    optional    integer    query    **Definition**
    Start time (timestamp in milliseconds). This parameter must be used together with **to**.
    **Constraints**
    from <= to
    **Range**
    The maximum range from **from** to **to** is 30 days.
    **Default Value**
    N/A
  --hosts
    optional    array<string>    query    **Definition**
    Domain name ID list. You can call the **ListHost** API to obtain it.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ids
    optional    array<string>    query    **Definition**
    List of event IDs. Fuzzy search is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instances
    optional    array<string>    query    **Definition**
    Engine instance ID list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ip_countries
    optional    array<string>    query    **Definition**
    List of countries where the client IP address belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ip_regions
    optional    array<string>    query    **Definition**
    List of provinces where the client IP address belongs. This parameter is valid only for provinces in China.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nactions
    optional    array<string>    query    **Definition**
    Protection action list (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
     - **block**: WAF blocks attacks.
     - **pass**: WAF allows requests.
     - **log**: WAF only logs detected attacks.
     - **captcha**: A verification code is required.
     - **cache**: Does not match
     - **mask**: Filter
     - **js_challenge**: JavaScript challenge
     - **advanced_captcha**: Advanced CAPTCHA verification
     - **abort_response**: Stop response
     - **desensitize**: Desensitize
    **Default Value**
    N/A
  --nattacks
    optional    array<string>    query    **Definition**
    Attack type (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
    - **xss**: XSS attacks
    - **botm**: BOT attack
    - **webshell**: website Trojans
    - **vuln**: other vulnerability exploits
    - **sqli**: SQL injections
    - **robot**: malicious crawlers
    - **rfi**: remote file inclusion attacks
    - **rce**: remote code execution
    - **ptr**: directory traversal attacks
    - **lfi**: local file inclusion attacks
    - **antileakage**: website information leakage
    - **iprank**: IP reputation database
    - **custom_whiteblackip**: IP address blacklist and whitelist
    - **custom_whiteip**: whitelist
    - **custom_blackip**: blacklist
    - **custom_robot**: scanner crawler
    - **custom_geoip**: geographic access control
    - **custom_idc_ip**: IDC intelligence
    - **custom_custom**: precise protection
    - **cmdi**: command injections
    - **cc**: CC attacks
    - **antitamper**: web tamper protection
    - **anticrawler**: anti-crawler
    - **third_bot_river**: third-party anti-crawler
    - **antiscan_high_freq_scan**: blocking of high-frequency scanning
    - **antiscan_dir_traversal**: directory traversal protection
    - **illegal**: unauthorized requests
    - **followed_action**: attacks that hit a known attack source rule
    - **advanced_bot**: BOT management
    - **llm_prompt_injection**: prompt injections
    - **llm_prompt_sensitive**: prompt violations
    - **llm_response_sensitive**: response violations
    **Default Value**
    N/A
  --ndomain
    optional    string    query    **Definition**
    Domain name (exclusion search criteria). Fuzzy search is supported.
    **Constraints**
    The **domain** and **ndomain** parameters cannot be queried at the same time. If both of them are specified, the **domain** parameter prevails.
    **Range**
    N/A
    **Default Value**
    N/A
  --nids
    optional    array<string>    query    **Definition**
    List of event IDs (exclusion search criteria). Fuzzy search is supported.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nip_countries
    optional    array<string>    query    **Definition**
    List of countries where the client IP address belongs (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nip_regions
    optional    array<string>    query    **Definition**
    List of identities where the client IP address belongs (exclusion search criteria). This parameter is valid only for provinces in China.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nrules
    optional    array<string>    query    **Definition**
    Rule ID list (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nsips
    optional    array<string>    query    **Definition**
    Client IP address list (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --nurls
    optional    array<string>    query    **Definition**
    URL list (exclusion search criteria).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    10
  --payload
    optional    string    query    **Definition**
    Malicious payloads (attack fragments identified by WAF):
    Basic web protection (SQL injection, XSS, and command injection): attack fragments identified by WAF
    CC attack protection rules: Number of requests that match a rule
    Precise protection, IP address blacklist and whitelist, and geolocation access control: N/A
    Known attack sources: User ID of a request that has an attack penalty
    Malicious crawler: User-Agent field that matches a rule
    Anti-crawler: JavaScript events: **js_verified** (JavaScript verification success) and **js_challenge** (sending JavaScript verification content) If a request fails to be validated, this column is left empty.
    Website information leakage: The filtering types are used for sensitive information filtering, including phone numbers, email addresses, and ID card numbers. The response codes are used for blocking.
    BOT attack: abnormal request characteristics that match the rule, such as User-Agent; or the scoring details of the AI behavior scan result
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --query_mode
    optional    string    query    **Definition**
    Query mode, which only affects the **sip** and **url** parameters.
    **Constraints**
    N/A
    **Range**
    - **equal**: exact query
    - **include**: fuzzy query
    **Default Value**
    include
  --recent
    optional    string    query    **Definition**
    Time range for querying logs. You need to specify either parameter **recent**, or parameters **from** and **to**. If both parameter **recent** and parameter **from** or **to** are specified, **recent** takes effect.
    **Constraints**
    N/A
    **Range**
     - **yesterday**: yesterday
     - **today**: today
     - **3days**: last 3 days
     - **1week**: last 7 days
     - **1month**: last 30 days
    **Default Value**
    N/A
  --response_codes
    optional    array<string>    query    **Definition**
    Response code list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rules
    optional    array<string>    query    **Definition**
    Rule ID list
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sip
    optional    string    query    **Definition**
    Client IP address. If the value of **query_mode** is **equal**, exact query is performed. Otherwise, fuzzy query is performed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sips
    optional    array<string>    query    **Definition**
    Client IP address list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_direction
    optional    string    query    **Definition**
    Sorting direction
    **Constraints**
    N/A
    **Range**
    - **desc**: descending.
    - **asc**: ascending.
    **Default Value**
    desc
  --sort_key
    optional    string    query    **Definition**
    Sorting field. The default value is **attack_time**. If you select another field, the records are sorted by the specified field and **attack_time**.
    **Constraints**
    N/A
    **Range**
    - **attack_time**: attack time
    - **sort_ip**: client IP address
    - **host**: domain name
    - **geo_str**: geographical location
    - **component**: application component
    - **rule**: rule ID
    - **attack**: event type (attack type)
    **Default Value**
    attack_time
  --to
    optional    integer    query    **Definition**
    End time (timestamp in milliseconds). This parameter must be used together with **from**.
    **Constraints**
    The maximum range from **from** to **to** is 30 days.
    **Range**
    The end time cannot be later than the end time of the current day.
    **Default Value**
    N/A
  --url
    optional    string    query    **Definition**
    URL. If the value of **query_mode** is **equal**, exact query is performed. Otherwise, fuzzy query is performed.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --urls
    optional    array<string>    query    **Definition**
    URL list.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListEvent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListEvent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "actions": [
      "value1"
    ],
    "attacks": [
      "value1"
    ],
    "domain": "value",
    "domains": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "from": 1,
    "hosts": [
      "value1"
    ],
    "ids": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "ip_countries": [
      "value1"
    ],
    "ip_regions": [
      "value1"
    ],
    "nactions": [
      "value1"
    ],
    "nattacks": [
      "value1"
    ],
    "ndomain": "value",
    "nids": [
      "value1"
    ],
    "nip_countries": [
      "value1"
    ],
    "nip_regions": [
      "value1"
    ],
    "nrules": [
      "value1"
    ],
    "nsips": [
      "value1"
    ],
    "nurls": [
      "value1"
    ],
    "page": 1,
    "pagesize": 1,
    "payload": "value",
    "query_mode": "value",
    "recent": "value",
    "response_codes": [
      "value1"
    ],
    "rules": [
      "value1"
    ],
    "sip": "value",
    "sips": [
      "value1"
    ],
    "sort_direction": "value",
    "sort_key": "value",
    "to": 1,
    "url": "value",
    "urls": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of attack events.
  items.[N].id
    string    Event ID.
  items.[N].time
    integer    Timestamp when the attack occurred (unit: ms).
  items.[N].policyid
    string    Policy ID.
  items.[N].sip
    string    Source IP address, which is the IP address of the web visitor, or potential attacker.
  items.[N].host
    string    Domain name.
  items.[N].url
    string    Attacked URL.
  items.[N].attack
    string    Attack types:
     - **vuln**: other attack types
     - **sqli**: SQL injections
     - **lfi**: local file inclusion attacks
     - **cmdi**: command injections
     - **xss**: XSS attacks
     - **robot**: malicious crawlers
     - **rfi**: remote file inclusion attacks
     - **custom_custom**: precise protection
     - **webshell**: website Trojans
    - **custom_whiteblackip**: attacks blocked based on blacklist and whitelist settings
    - **custom_geoip**: attacks blocked based on geographic locations
     - **antitamper**: anti-tamper events
    - **anticrawler**: anti-crawler events
    - **leakage**: website data leakage prevention
     - **illegal**: unauthorized requests
    - **antiscan_high_freq_scan**: blocking of high-frequency scanning
    - **antiscan_dir_traversal**: directory traversal protection
  items.[N].rule
    string    ID of the hit rule.
  items.[N].payload
    string    Malicious payload:
    Basic web protection (SQL injection, XSS, and command injection): attack fragments identified by WAF
    CC attack protection rules: Number of requests that match a rule
    Precise protection, IP address blacklist and whitelist, and geolocation access control: N/A
    Known attack sources: User ID of a request that has an attack penalty
    Anti-crawler protection: User-Agent field that matches a rule
    Anti-crawler: JavaScript events: **js_verified** (JavaScript verification success) and **js_challenge** (sending JavaScript verification content) If a request fails to be validated, this column is left empty.
    Website information leakage: The filtering types are used for sensitive information filtering, including phone numbers, email addresses, and ID card numbers. The response codes are used for blocking.
    Bot attack: abnormal request characteristics that match the rule, such as User-Agent; or the scoring details of the AI behavior scan result
  items.[N].payload_location
    string    Malicious payload location.
  items.[N].action
    string    Protective action.
  items.[N].request_line
    string    Request method and path.
  items.[N].headers
    object    HTTP request header.
  items.[N].cookie
    string    Request cookie.
  items.[N].status
    string    Response code status.
  items.[N].process_time
    integer    Processing duration.
  items.[N].region
    string    Geographical location.
  items.[N].host_id
    string    Domain name ID.
  items.[N].response_time
    integer    Response duration.
  items.[N].response_size
    integer    Response body size.
  items.[N].response_body
    string    Response body.
  items.[N].request_body
    string    Request body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": "block",
      "attack": "lfi",
      "cookie": "HWWAFSESID=2a1d773f9199d40a53; HWWAFSESTIME=1650525961805",
      "headers": {
        "accept": "*/*",
        "accept-encoding": "gzip",
        "accept-language": "en",
        "host": "x.x.x.x",
        "lb-id": "2f5f15ce-08f4-4df0-9899-ec0cc1fcdc52",
        "ls-id": "xxxxx-xxxxx-xxxx-xxxx-9c302cb7c54a",
        "user-agent": "Mozilla/5.0 (Windows NT 5.1) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/35.0.2309.372 Safari/537.36"
      },
      "host": "x.x.x.x:xxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "host_id": "6fbe595e7b874dbbb1505da3e8579b54",
      "id": "04-0000-0000-0000-21120220421152601-2f7a5ceb",
      "payload": " file=../../../../../../../../../../etc/passwd",
      "payload_location": "params",
      "policyid": "25f1d179896e4e3d87ceac0598f48d00",
      "process_time": 2,
      "region": "BJ",
      "request_body": "{}",
      "request_line": "GET /osclass/oc-admin/index.php?page=appearance\u0026action=render\u0026file=../../../../../../../../../../etc/passwd",
      "response_body": "",
      "response_size": 3318,
      "response_time": 0,
      "rule": "040002",
      "sip": "x.x.x.x",
      "status": "418",
      "time": 1650525961000,
      "url": "/osclass/oc-admin/index.php"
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

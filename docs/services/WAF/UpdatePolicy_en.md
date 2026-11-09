# UpdatePolicy

This API is used to update a policy. The request body can contain only the part to be updated.

- Service: WAF (WAF)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/waf/policy/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    Protection policy ID. You can call the **ListPolicy** API to obtain the policy ID.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --action.category
    optional    string    body    Protective action for basic web protection (**log**: log only; **block**: block).
  --action.followed_action_id
    optional    string    body    ID of the known attack source rule.
  --bind_host.[N].hostname
    optional    string    body    Domain name.
  --bind_host.[N].id
    optional    string    body    Domain name ID.
  --bind_host.[N].mode
    optional    string    body    This parameter is required only in dedicated mode.
  --bind_host.[N].waf_type
    optional    string    body    Domain name mode. **cloud**: cloud mode. **premium**: dedicated mode.
  --extend.{*}
    optional    string    body    Extended field, which is used to store check configurations in basic web protection. When the field is modified to **shiro_rememberMe_enable**, **deep_decode**, or **check_all_headers**, an additional **extend** field nesting is required. For example, if the **key** is **extend**, the value is {"shiro_rememberMe_enable":true}.
  --full_detection
    optional    boolean    body    Detection mode in the precise protection rule.
     - **false**: Instant detection. If a request matches a configured precise protection rule, WAF immediately ends threat detection and blocks the request.
     - **true**: Full detection. If a request matches a configured precise protection rule, WAF does not block the request immediately. Instead, WAF continues to detect other threats and then blocks the request.
  --hosts.[N]
    optional    array<string>    body    ID array of protected domain names bound to the protection policy.
  --level
    optional    integer    body    Basic web protection level.
     - **1**: low. At this level, only requests with obvious attack characteristics are blocked. If a large number of false alarms are reported, this level is recommended.
     - **2**: medium. This is the default level, which meets web protection requirements in most scenarios.
     - **3**: strict. At this level, WAF provides the finest granular protection and can intercept attacks with complex bypass features, such as Jolokia cyber attacks, common gateway interface (CGI) vulnerability detection, and Druid SQL injection attacks.
  --modulex_options.{*}
    optional    object    body    Configurations of intelligent access control protection items. Currently, this feature is still in the open beta test (OBT) phase and available only in certain sites.
  --name
    optional    string    body    Protection policy name.
  --options.anticrawler
    optional    boolean    body    Whether anti-crawler protection is enabled
  --options.antileakage
    optional    boolean    body    Whether information leakage prevention is enabled.
  --options.antitamper
    optional    boolean    body    Whether web tamper protection is enabled.
  --options.bot_enable
    optional    boolean    body    Whether website anti-crawler is enabled.
  --options.bot_manager_enable
    optional    boolean    body    Whether to enable bot manager
  --options.cc
    optional    boolean    body    Whether CC attack protection is enabled.
  --options.common
    optional    boolean    body    Whether general check is enabled.
  --options.crawler
    optional    boolean    body    This parameter is reserved. The value of this parameter is fixed at **true**. You can ignore this parameter.
  --options.crawler_engine
    optional    boolean    body    Whether the search engine check is enabled.
  --options.crawler_other
    optional    boolean    body    Whether other crawler check is enabled.
  --options.crawler_scanner
    optional    boolean    body    Whether the anti-crawler inspection is enabled.
  --options.crawler_script
    optional    boolean    body    Whether the JavaScript anti-crawler is enabled.
  --options.custom
    optional    boolean    body    Whether precise protection is enabled.
  --options.followed_action
    optional    boolean    body    Whether Attack Punishment is enabled
  --options.geoip
    optional    boolean    body    Whether geolocation access control is enabled.
  --options.ignore
    optional    boolean    body    Whether global protection whitelist protection is enabled.
  --options.modulex_enabled
    optional    boolean    body    Whether CC attack protection for moduleX is enabled. This feature is in the open beta test (OBT). During the OBT, only the log only mode is supported.
  --options.precise
    optional    boolean    body    Whether precise protection(Old Version) is enabled
  --options.privacy
    optional    boolean    body    Whether data masking is enabled.
  --options.webattack
    optional    boolean    body    Whether basic web protection is enabled.
  --options.webshell
    optional    boolean    body    Whether web shell detection is enabled.
  --options.whiteblackip
    optional    boolean    body    Whether blacklist and whitelist protection is enabled
  --robot_action.category
    optional    string    body    Protective action information in feature anti-crawler.
     - **log**: WAF only logs detected attacks.
     - **block**: WAF blocks detected attacks.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdatePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdatePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "block",
      "followed_action_id": "string"
    },
    "bind_host": [
      {
        "hostname": "string",
        "id": "string",
        "mode": "string",
        "waf_type": "string"
      }
    ],
    "extend": {
      "{*}": "value"
    },
    "full_detection": true,
    "hosts": [
      {}
    ],
    "level": 1,
    "modulex_options": {
      "{*}": "value"
    },
    "name": "string",
    "options": {
      "anticrawler": true,
      "antileakage": true,
      "antitamper": true,
      "bot_enable": true,
      "bot_manager_enable": true,
      "cc": true,
      "common": true,
      "crawler": true,
      "crawler_engine": true,
      "crawler_other": true,
      "crawler_scanner": true,
      "crawler_script": true,
      "custom": true,
      "followed_action": true,
      "geoip": true,
      "ignore": true,
      "modulex_enabled": true,
      "precise": true,
      "privacy": true,
      "webattack": true,
      "webshell": true,
      "whiteblackip": true
    },
    "robot_action": {
      "category": "string"
    }
  },
  "path": {
    "policy_id": "value",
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
hcloud WAF UpdatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Protection policy ID.
  name
    string    Protection policy name.
  level
    integer    Basic web protection level.
     - **1**: low. At this level, only requests with obvious attack characteristics are blocked. If a large number of false alarms are reported, this level is recommended.
     - **2**: medium. This is the default level, which meets web protection requirements in most scenarios.
     - **3**: strict. At this level, WAF provides the finest granular protection and can intercept attacks with complex bypass features, such as Jolokia cyber attacks, common gateway interface (CGI) vulnerability detection, and Druid SQL injection attacks.
  full_detection
    boolean    Detection mode in the precise protection rule.
     - **false**: Instant detection. If a request matches a configured precise protection rule, WAF immediately ends threat detection and blocks the request.
     - **true**: Full detection. If a request matches a configured precise protection rule, WAF does not block the request immediately. Instead, WAF continues to detect other threats and then blocks the request.
  robot_action.category
    string    Protective action information in feature anti-crawler.
     - **log**: WAF only logs detected attacks.
     - **block**: WAF blocks detected attacks.
  action.category
    string    Protective action for basic web protection (**log**: log only; **block**: block).
  action.followed_action_id
    string    ID of the known attack source rule.
  options.webattack
    boolean    Whether basic web protection is enabled.
  options.common
    boolean    Whether general check is enabled.
  options.crawler
    boolean    This parameter is reserved. The value of this parameter is fixed at **true**. You can ignore this parameter.
  options.crawler_engine
    boolean    Whether the search engine check is enabled.
  options.crawler_scanner
    boolean    Whether the anti-crawler inspection is enabled.
  options.crawler_script
    boolean    Whether the JavaScript anti-crawler is enabled.
  options.crawler_other
    boolean    Whether other crawler check is enabled.
  options.webshell
    boolean    Whether web shell detection is enabled.
  options.cc
    boolean    Whether CC attack protection is enabled.
  options.custom
    boolean    Whether precise protection is enabled.
  options.precise
    boolean    Whether precise protection(Old Version) is enabled
  options.whiteblackip
    boolean    Whether blacklist and whitelist protection is enabled
  options.geoip
    boolean    Whether geolocation access control is enabled.
  options.ignore
    boolean    Whether global protection whitelist protection is enabled.
  options.privacy
    boolean    Whether data masking is enabled.
  options.antitamper
    boolean    Whether web tamper protection is enabled.
  options.anticrawler
    boolean    Whether anti-crawler protection is enabled
  options.antileakage
    boolean    Whether information leakage prevention is enabled.
  options.followed_action
    boolean    Whether Attack Punishment is enabled
  options.bot_enable
    boolean    Whether website anti-crawler is enabled.
  options.modulex_enabled
    boolean    Whether CC attack protection for moduleX is enabled. This feature is in the open beta test (OBT). During the OBT, only the log only mode is supported.
  options.bot_manager_enable
    boolean    Whether to enable bot manager
  modulex_options.{*}
    object    Configurations of intelligent access control protection items. Currently, this feature is still in the open beta test (OBT) phase and available only in certain sites.
  hosts.[N]
    array<string>    ID array of protected domain names bound to the protection policy.
  bind_host.[N].id
    string    Domain name ID.
  bind_host.[N].hostname
    string    Domain name.
  bind_host.[N].waf_type
    string    Domain name mode. **cloud**: cloud mode. **premium**: dedicated mode.
  bind_host.[N].mode
    string    This parameter is required only in dedicated mode.
  extend.{*}
    string    Extended field, which is used to store the switch configuration of basic web protection.
  timestamp
    integer    Time the protection policy was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "log"
  },
  "bind_host": [
    {
      "hostname": "www.demo.com",
      "id": "c0268b883a854adc8a2cd352193b0e13",
      "waf_type": "cloud"
    }
  ],
  "full_detection": false,
  "hosts": [
    "c0268b883a854adc8a2cd352193b0e13"
  ],
  "id": "38ff0cb9a10e4d5293c642bc0350fa6d",
  "level": 2,
  "name": "demo",
  "options": {
    "antileakage": false,
    "antitamper": true,
    "bot_enable": true,
    "cc": true,
    "common": true,
    "crawler": true,
    "crawler_engine": false,
    "crawler_other": false,
    "crawler_scanner": true,
    "crawler_script": false,
    "custom": true,
    "geoip": true,
    "ignore": true,
    "privacy": true,
    "webattack": true,
    "webshell": false,
    "whiteblackip": false
  },
  "timestamp": 1650529538732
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

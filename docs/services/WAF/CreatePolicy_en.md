# CreatePolicy

This API is used to create a protection policy. The system configures some default configuration items when generating the policy. To modify the default configuration items, call the API for updating the protection policy.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/waf/policy`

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
     - **A specific enterprise project ID**: Enter a maximum of 36 characters.
    
    **Default Value**
    0
  --name
    required    string    body    Policy name (The policy name can contain only digits, letters, and underscores (_) and cannot exceed 64 characters.)
  --log_action_replaced
    optional    boolean    body    Enabling basic web protection to block traffic when **Log only** is set for **Protective Action** for a CC attack protection or precise protection rule. The default value is **true**.
```

## Examples

```bash
hcloud WAF CreatePolicy --cli-profile=profileName --project_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "bind_host": [],
  "extend": {},
  "full_detection": false,
  "hosts": [],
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
    "modulex_enabled": false,
    "privacy": true,
    "webattack": true,
    "webshell": false,
    "whiteblackip": true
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
### Error response example (HTTP 403)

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

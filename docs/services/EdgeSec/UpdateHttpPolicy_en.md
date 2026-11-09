# UpdateHttpPolicy

This API is used to update a protection policy.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `PUT /v1/edgesec/configuration/http/policies/{{policy_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Policy ID.
  --action.category
    optional    string    body    Protection level.
  --action.followed_action_id
    optional    string    body    Attack penalty rule ID.
  --extend.{*}
    optional    string    body    Extended field.
  --full_detection
    optional    boolean    body    Detection mode in the precise protection rule.
  --level
    optional    integer    body    Protection level.
  --name
    optional    string    body    Protection policy name.
  --options.anticrawler
    optional    boolean    body    Whether the JavaScript anti-crawler rule is enabled.
  --options.antileakage
    optional    boolean    body    Whether the information leakage prevention is enabled.
  --options.antitamper
    optional    boolean    body    Whether the web tamper protection is enabled.
  --options.bot_enable
    optional    boolean    body    Whether full anti-crawler protection is enabled.
  --options.cc
    optional    boolean    body    Whether the CC attack protection rule is enabled.
  --options.common
    optional    boolean    body    Whether general check is enabled.
  --options.crawler
    optional    boolean    body    Whether anti-crawler protection with feature libraries is enabled.
  --options.crawler_engine
    optional    boolean    body    Whether the search engine is enabled.
  --options.crawler_other
    optional    boolean    body    Whether other crawler check is enabled.
  --options.crawler_scanner
    optional    boolean    body    Whether the scanner is enabled.
  --options.crawler_script
    optional    boolean    body    Whether the JavaScript anti-crawler is enabled.
  --options.custom
    optional    boolean    body    Whether precise protection is enabled.
  --options.followed_action
    optional    boolean    body    Whether known attack source detection is enabled.
  --options.geoip
    optional    boolean    body    Whether the geolocation rule is enabled.
  --options.ignore
    optional    boolean    body    Whether false alarm masking is enabled.
  --options.privacy
    optional    boolean    body    Whether data masking is enabled.
  --options.third_bot_river
    optional    boolean    body    Whether the third-party BOT is enabled
  --options.webattack
    optional    boolean    body    Whether basic web protection is enabled.
  --options.webshell
    optional    boolean    body    Whether web shell detection is enabled
  --options.whiteblackip
    optional    boolean    body    Whether blacklist and whitelist protection is enabled.
  --robot_action.category
    optional    string    body    Protection level.
  --robot_action.followed_action_id
    optional    string    body    Attack penalty rule ID.
  --third_bot_options.river_config.connect_timeout
    optional    integer    body    Connection timeout (ms).
  --third_bot_options.river_config.read_timeout
    optional    integer    body    Read timeout (ms).
  --third_bot_options.river_config.send_timeout
    optional    integer    body    Write timeout (ms).
  --third_bot_options.river_config.site_id
    optional    string    body    River Security site ID.
  --third_bot_options.river_config.site_name
    optional    string    body    River Security site name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec UpdateHttpPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec UpdateHttpPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": {
      "category": "string",
      "followed_action_id": "string"
    },
    "extend": {
      "{*}": "value"
    },
    "full_detection": true,
    "level": 0,
    "name": "string",
    "options": {
      "anticrawler": true,
      "antileakage": true,
      "antitamper": true,
      "bot_enable": true,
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
      "privacy": true,
      "third_bot_river": true,
      "webattack": true,
      "webshell": true,
      "whiteblackip": true
    },
    "robot_action": {
      "category": "string",
      "followed_action_id": "string"
    },
    "third_bot_options": {
      "river_config": {
        "connect_timeout": 0,
        "read_timeout": 0,
        "send_timeout": 0,
        "site_id": "string",
        "site_name": "string"
      }
    }
  },
  "path": {
    "policy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec UpdateHttpPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Policy ID.
  name
    string    Protection policy name.
  level
    integer    Protection level.
  full_detection
    boolean    Detection mode in the precise protection rule.
  action.category
    string    Protection level.
  action.followed_action_id
    string    Attack penalty rule ID.
  robot_action.category
    string    Protection level.
  robot_action.followed_action_id
    string    Attack penalty rule ID.
  options.webattack
    boolean    Whether basic web protection is enabled.
  options.common
    boolean    Whether general check is enabled.
  options.bot_enable
    boolean    Whether full anti-crawler protection is enabled.
  options.crawler
    boolean    Whether anti-crawler protection with feature libraries is enabled.
  options.crawler_engine
    boolean    Whether the search engine is enabled.
  options.crawler_scanner
    boolean    Whether the scanner is enabled.
  options.crawler_script
    boolean    Whether the JavaScript anti-crawler is enabled.
  options.crawler_other
    boolean    Whether other crawler check is enabled.
  options.webshell
    boolean    Whether web shell detection is enabled
  options.cc
    boolean    Whether the CC attack protection rule is enabled.
  options.custom
    boolean    Whether precise protection is enabled.
  options.followed_action
    boolean    Whether known attack source detection is enabled.
  options.whiteblackip
    boolean    Whether blacklist and whitelist protection is enabled.
  options.geoip
    boolean    Whether the geolocation rule is enabled.
  options.ignore
    boolean    Whether false alarm masking is enabled.
  options.privacy
    boolean    Whether data masking is enabled.
  options.antitamper
    boolean    Whether the web tamper protection is enabled.
  options.antileakage
    boolean    Whether the information leakage prevention is enabled.
  options.anticrawler
    boolean    Whether the JavaScript anti-crawler rule is enabled.
  options.third_bot_river
    boolean    Whether the third-party BOT is enabled
  bind_host.[N].id
    string    Domain name ID.
  bind_host.[N].hostname
    string    Domain name.
  extend.{*}
    string    Extended field.
  third_bot_options.{*}
    object    Third-party BOT operation.
  wap_managed_ruleset_id
    string    ID of the hosting rule set for basic web protection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": {
    "category": "string",
    "followed_action_id": "string"
  },
  "bind_host": [
    {
      "hostname": "string",
      "id": "string"
    }
  ],
  "extend": {
    "{*}": "string"
  },
  "full_detection": true,
  "id": "string",
  "level": 0,
  "name": "string",
  "options": {
    "anticrawler": true,
    "antileakage": true,
    "antitamper": true,
    "bot_enable": true,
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
    "privacy": true,
    "third_bot_river": true,
    "webattack": true,
    "webshell": true,
    "whiteblackip": true
  },
  "robot_action": {
    "category": "string",
    "followed_action_id": "string"
  },
  "third_bot_options": {
    "{*}": {}
  },
  "wap_managed_ruleset_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

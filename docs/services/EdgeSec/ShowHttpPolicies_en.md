# ShowHttpPolicies

This API is used to query the protection policy list.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/configuration/http/policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    ID of the enterprise project. It can be obtained by calling the ListEnterpriseProject API of EPS.
  --hostname
    optional    string    query    Domain name used for fuzzy query
  --name
    optional    string    query    Policy name used for fuzzy query
  --page
    optional    integer    query    Page number, which is required for pagination query.
  --pagesize
    optional    integer    query    Pagination query parameter. The number of records displayed on each page is specified by pagesize.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "hostname": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of policies.
  items.[N].id
    string    Policy ID.
  items.[N].name
    string    Protection policy name.
  items.[N].level
    integer    Protection level.
  items.[N].full_detection
    boolean    Detection mode in the precise protection rule.
  items.[N].action.category
    string    Protection level.
  items.[N].action.followed_action_id
    string    Attack penalty rule ID.
  items.[N].robot_action.category
    string    Protection level.
  items.[N].robot_action.followed_action_id
    string    Attack penalty rule ID.
  items.[N].options.webattack
    boolean    Whether basic web protection is enabled.
  items.[N].options.common
    boolean    Whether general check is enabled.
  items.[N].options.bot_enable
    boolean    Whether full anti-crawler protection is enabled.
  items.[N].options.crawler
    boolean    Whether anti-crawler protection with feature libraries is enabled.
  items.[N].options.crawler_engine
    boolean    Whether the search engine is enabled.
  items.[N].options.crawler_scanner
    boolean    Whether the scanner is enabled.
  items.[N].options.crawler_script
    boolean    Whether the JavaScript anti-crawler is enabled.
  items.[N].options.crawler_other
    boolean    Whether other crawler check is enabled.
  items.[N].options.webshell
    boolean    Whether web shell detection is enabled
  items.[N].options.cc
    boolean    Whether the CC attack protection rule is enabled.
  items.[N].options.custom
    boolean    Whether precise protection is enabled.
  items.[N].options.followed_action
    boolean    Whether known attack source detection is enabled.
  items.[N].options.whiteblackip
    boolean    Whether blacklist and whitelist protection is enabled.
  items.[N].options.geoip
    boolean    Whether the geolocation rule is enabled.
  items.[N].options.ignore
    boolean    Whether false alarm masking is enabled.
  items.[N].options.privacy
    boolean    Whether data masking is enabled.
  items.[N].options.antitamper
    boolean    Whether the web tamper protection is enabled.
  items.[N].options.antileakage
    boolean    Whether the information leakage prevention is enabled.
  items.[N].options.anticrawler
    boolean    Whether the JavaScript anti-crawler rule is enabled.
  items.[N].options.third_bot_river
    boolean    Whether the third-party BOT is enabled
  items.[N].bind_host.[N].id
    string    Domain name ID.
  items.[N].bind_host.[N].hostname
    string    Domain name.
  items.[N].extend.{*}
    string    Extended field.
  items.[N].third_bot_options.{*}
    object    Third-party BOT operation.
  items.[N].wap_managed_ruleset_id
    string    ID of the hosting rule set for basic web protection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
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
  ],
  "total": 0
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

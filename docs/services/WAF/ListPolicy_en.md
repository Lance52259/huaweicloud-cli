# ListPolicy

This API is used to query the protection policy list.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
  --name
    optional    string    query    Policy name.
  --page
    optional    integer    query    Page number of the data to be returned in a query. The default value is 1, indicating that data on the first page is returned.
  --pagesize
    optional    integer    query    Number of results on each page in a pagination query. The value range is 1 to 100. The default value is **10**, indicating that each page contains 10 results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "name": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of policies.
  items.[N].id
    string    Protection policy ID.
  items.[N].name
    string    Protection policy name.
  items.[N].level
    integer    Basic web protection level.
     - **1**: low. At this level, only requests with obvious attack characteristics are blocked. If a large number of false alarms are reported, this level is recommended.
     - **2**: medium. This is the default level, which meets web protection requirements in most scenarios.
     - **3**: strict. At this level, WAF provides the finest granular protection and can intercept attacks with complex bypass features, such as Jolokia cyber attacks, common gateway interface (CGI) vulnerability detection, and Druid SQL injection attacks.
  items.[N].full_detection
    boolean    Detection mode in the precise protection rule.
     - **false**: Instant detection. If a request matches a configured precise protection rule, WAF immediately ends threat detection and blocks the request.
     - **true**: Full detection. If a request matches a configured precise protection rule, WAF does not block the request immediately. Instead, WAF continues to detect other threats and then blocks the request.
  items.[N].robot_action.category
    string    Protective action information in feature anti-crawler.
     - **log**: WAF only logs detected attacks.
     - **block**: WAF blocks detected attacks.
  items.[N].action.category
    string    Protective action for basic web protection (**log**: log only; **block**: block).
  items.[N].action.followed_action_id
    string    ID of the known attack source rule.
  items.[N].options.webattack
    boolean    Whether basic web protection is enabled.
  items.[N].options.common
    boolean    Whether general check is enabled.
  items.[N].options.crawler
    boolean    This parameter is reserved. The value of this parameter is fixed at **true**. You can ignore this parameter.
  items.[N].options.crawler_engine
    boolean    Whether the search engine check is enabled.
  items.[N].options.crawler_scanner
    boolean    Whether the anti-crawler inspection is enabled.
  items.[N].options.crawler_script
    boolean    Whether the JavaScript anti-crawler is enabled.
  items.[N].options.crawler_other
    boolean    Whether other crawler check is enabled.
  items.[N].options.webshell
    boolean    Whether web shell detection is enabled.
  items.[N].options.cc
    boolean    Whether CC attack protection is enabled.
  items.[N].options.custom
    boolean    Whether precise protection is enabled.
  items.[N].options.precise
    boolean    Whether precise protection(Old Version) is enabled
  items.[N].options.whiteblackip
    boolean    Whether blacklist and whitelist protection is enabled
  items.[N].options.geoip
    boolean    Whether geolocation access control is enabled.
  items.[N].options.ignore
    boolean    Whether global protection whitelist protection is enabled.
  items.[N].options.privacy
    boolean    Whether data masking is enabled.
  items.[N].options.antitamper
    boolean    Whether web tamper protection is enabled.
  items.[N].options.anticrawler
    boolean    Whether anti-crawler protection is enabled
  items.[N].options.antileakage
    boolean    Whether information leakage prevention is enabled.
  items.[N].options.followed_action
    boolean    Whether Attack Punishment is enabled
  items.[N].options.bot_enable
    boolean    Whether website anti-crawler is enabled.
  items.[N].options.modulex_enabled
    boolean    Whether CC attack protection for moduleX is enabled. This feature is in the open beta test (OBT). During the OBT, only the log only mode is supported.
  items.[N].options.bot_manager_enable
    boolean    Whether to enable bot manager
  items.[N].modulex_options.{*}
    object    Configurations of intelligent access control protection items. Currently, this feature is still in the open beta test (OBT) phase and available only in certain sites.
  items.[N].hosts.[N]
    array<string>    ID array of protected domain names bound to the protection policy.
  items.[N].bind_host.[N].id
    string    Domain name ID.
  items.[N].bind_host.[N].hostname
    string    Domain name.
  items.[N].bind_host.[N].waf_type
    string    Domain name mode. **cloud**: cloud mode. **premium**: dedicated mode.
  items.[N].bind_host.[N].mode
    string    This parameter is required only in dedicated mode.
  items.[N].extend.{*}
    string    Extended field, which is used to store the switch configuration of basic web protection.
  items.[N].timestamp
    integer    Time the protection policy was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": {
        "category": "log"
      },
      "bind_host": [],
      "extend": {},
      "full_detection": false,
      "hosts": [],
      "id": "41cba8aee2e94bcdbf57460874205494",
      "level": 2,
      "name": "policy_2FHwFOKz",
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
      "timestamp": 1650527546218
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

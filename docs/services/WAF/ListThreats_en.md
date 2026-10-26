# ListThreats

This API is used to query the distribution of event types.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/event/attack/type`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
    ID list of domain names to be queried, which can be obtained by calling the API for querying domain names protected by dedicated WAF engines (ListPremiumHost) or the API for querying domain names protected by cloud WAF (ListHost). If no parameter is specified, data of all domain names is queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instances
    optional    array<string>    query    **Definition**
    List of instance IDs for the query. You can obtain it by calling the **ListInstance** API for querying the list of dedicated WAF instances.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recent
    optional    string    query    **Definition**
    Query time range. You need to specify either parameter **recent**, or parameters **from** and **to**. If both parameter **recent** and parameter **from** or **to** are specified, **recent** takes effect.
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
  --to
    optional    integer    query    **Definition**
    End time (timestamp in milliseconds). This parameter must be used together with **from**.
    **Constraints**
    The maximum range from **from** to **to** is 30 days.
    **Range**
    The end time cannot be later than the end time of the current day.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListThreats --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListThreats --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "hosts": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "recent": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListThreats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  xss
    integer    Number of XSS attacks detected within the time range.
  sqli
    integer    Number of sqli attacks detected within the time range.
  cmdi
    integer    Number of cmdi attacks detected within the time range.
  lfi
    integer    Number of lfi attacks detected within the time range.
  rfi
    integer    Number of rfi attacks detected within the time range.
  webshell
    integer    Number of web shell attacks detected within the time range.
  robot
    integer    Number of malicious crawlers detected within the time range.
  cc
    integer    Number of CC attacks detected within the time range.
  custom
    integer    Number of attacks that match user-defined rules within the time range.
  whiteblackip
    integer    Number of attacks that match blacklist or whitelist rules within the time range.
  antileakage
    integer    Number of anti-leakage events detected within the time range.
  antitamper
    integer    Number of anti-tamper events detected within the time range.
  llm_prompt_injection
    integer    Number of prompt injection attacks detected within the time range.
  llm_prompt_sensitive
    integer    Number of prompt compliance checks detected within the time range.
  llm_response_sensitive
    integer    Number of response compliance checks detected within the time range.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "antileakage": 28,
  "antitamper": 14,
  "cc": 217,
  "cmdi": 32,
  "custom": 63,
  "lfi": 17,
  "llm_prompt_injection": 94,
  "llm_prompt_sensitive": 28,
  "llm_response_sensitive": 14,
  "rfi": 9,
  "robot": 328,
  "sqli": 89,
  "webshell": 45,
  "whiteblackip": 94,
  "xss": 156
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

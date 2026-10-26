# ListBotMRequestDistribution

Query bot request distribution in BotM

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/overviews/bot-manager/bot-request-distribution`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    End time
  --start_time
    required    integer    query    Start time
  --domains
    optional    array<string>    query    Domain name, list of domain names to query, choose one between hosts and domains, if both have values, hosts takes precedence
  --enterprise_project_id
    optional    string    query    Enterprise project ID
  --hosts
    optional    array<string>    query    Domain name
  --region
    optional    string    query    Region
  --site
    optional    string    query    Site
  --tenant_id
    optional    string    query    Tenant ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListBotMRequestDistribution --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListBotMRequestDistribution --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domains": [
      "value1"
    ],
    "end_time": 1,
    "enterprise_project_id": "value",
    "hosts": [
      "value1"
    ],
    "region": "value",
    "site": "value",
    "start_time": 1,
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListBotMRequestDistribution --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  normal_bucket.count
    integer    **Definition**
    Total number of normal requests.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  bot_classification_bucket.total
    integer    **Definition**
    Total number of bot requests.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  bot_classification_bucket.items.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  bot_classification_bucket.items.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  action_bucket.total
    integer    **Definition**
    Statistics for all protective actions.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
  action_bucket.items.[N].key
    string    **Definition**
    Statistics key, such as the bot type and domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  action_bucket.items.[N].count
    integer    **Definition**
    Number of hit requests corresponding to the key.
    **Constraints**
    N/A
    **Range**
    ≥0
    **Default Value**
    0
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_bucket": {
    "items": [
      {
        "count": 0,
        "key": "pass"
      },
      {
        "count": 0,
        "key": "log"
      },
      {
        "count": 0,
        "key": "js_challenge"
      },
      {
        "count": 0,
        "key": "advanced_captcha"
      },
      {
        "count": 0,
        "key": "block"
      }
    ],
    "total": 0
  },
  "bot_classification_bucket": {
    "items": [
      {
        "count": 0,
        "key": "1"
      },
      {
        "count": 0,
        "key": "2"
      },
      {
        "count": 0,
        "key": "3"
      },
      {
        "count": 0,
        "key": "4"
      }
    ],
    "total": 0
  },
  "normal_bucket": {
    "count": 0
  }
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

# ShowHttpStatistics

This API is used to query website request statistics.

- Service: EdgeSec (EdgeSec)
- API Version: v2
- Request: `GET /v1/edgesec/stat/http/overviews/statistics`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --from
    required    integer    query    Start time
  --to
    required    integer    query    End time
  --domain_name
    optional    string    query    Domain name.
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS). The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EdgeSec ShowHttpStatistics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EdgeSec ShowHttpStatistics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EdgeSec ShowHttpStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].attack_category
    string    Attack type.
  [N].stat_num
    integer    Statistical quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "attack_category": "PRECISE",
    "stat_num": 100
  },
  {
    "attack_category": "CC",
    "stat_num": 100
  },
  {
    "attack_category": "CRAWLER",
    "stat_num": 100
  },
  {
    "attack_category": "WEB_ATTACK",
    "stat_num": 100
  },
  {
    "attack_category": "ATTACK",
    "stat_num": 100
  }
]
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

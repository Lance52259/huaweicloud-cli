# AddScanJob

This API is used to create a sensitive data scanning task with parameters such as task name, scanning mode, scanning period, scanning rule group, and scanning time.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/scan/job`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --asset_ids.[N]
    required    array<string>    body    Asset ID list
  --cycle
    required    string    body    Scanning period, which can be DAY, WEEK, MONTH, or ONCE.
  --name
    required    string    body    Scanning task name
  --rule_group_ids.[N]
    required    array<string>    body    Rule group ID list
  --open
    optional    boolean    body    Whether to enable the task
  --start_time
    optional    integer    body    Start time of a scanning task
  --time_zone
    optional    string    body    Time zone
  --topic_urn
    optional    string    body    Unique resource identifier of a topic
  --use_nlp
    optional    boolean    body    Whether to use NLP
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC AddScanJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddScanJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_ids": [
      {}
    ],
    "cycle": "ONCE",
    "name": "string",
    "open": true,
    "rule_group_ids": [
      {}
    ],
    "start_time": 0,
    "time_zone": "string",
    "topic_urn": "string",
    "use_nlp": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC AddScanJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

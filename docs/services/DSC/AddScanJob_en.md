# AddScanJob

This API is used to create a sensitive data scanning task with parameters such as task name, scanning mode, scanning period, scanning rule group, and scanning time.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/scan/job`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DSC AddScanJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddScanJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asset_ids": [
      {}
    ],
    "cycle": "value",
    "name": "value",
    "open": true,
    "rule_group_ids": [
      {}
    ],
    "start_time": 1,
    "time_zone": "value",
    "topic_urn": "value",
    "use_nlp": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DSC AddScanJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

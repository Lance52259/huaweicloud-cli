# ListLogHistogram

Query the number of keywords.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/keyword-count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    string    body    end time
  --group_id
    required    string    body    Log group ID
  --key_word
    required    string    body    keyword
  --start_time
    required    string    body    start time
  --step_interval
    required    integer    body    Step Interval
  --stream_id
    required    string    body    Log stream ID
  --is_iterative
    optional    boolean    body    Log iteration query. The default value is false, indicating that iteration is disabled. The default value is true, indicating that iteration is enabled.
```

## Examples

1. Run `hcloud LTS ListLogHistogram --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListLogHistogram --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_time": "value",
    "group_id": "value",
    "is_iterative": true,
    "key_word": "value",
    "start_time": "value",
    "step_interval": 1,
    "stream_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS ListLogHistogram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"count\": 1,\n    \"histogram\"：\"[{\\\"num\\\":1,\\\"startTime\\\":1637821594579,\\\"endTime\\\":1637821595000}{\\\"num\\\":0,\\\"startTime\\\":1637821654000,\\\"endTime\\\":1637821654579}]\"\n}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.403",
  "error_msg": "projectId unsafe"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "Internal Server Error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListLogHistogram

Query the number of keywords.

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/lts/keyword-count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListLogHistogram --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListLogHistogram --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListLogHistogram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

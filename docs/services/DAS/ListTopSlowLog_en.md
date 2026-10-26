# ListTopSlowLog

Querying the List of Top Slow SQL Statements

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/top-slow-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --num
    required    integer    query    TOP num
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListTopSlowLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListTopSlowLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "num": 1,
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListTopSlowLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_slow_log_list.[N].instance_id
    string    instance id
  top_slow_log_list.[N].instance_name
    string    number of instance
  top_slow_log_list.[N].slow_log_num
    integer    number of slow log
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_slow_log_list": [
    {
      "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
      "instance_name": "DAS-MYSQL-AT",
      "slow_log_num": 21
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

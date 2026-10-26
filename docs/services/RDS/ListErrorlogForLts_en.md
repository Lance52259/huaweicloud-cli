# ListErrorlogForLts

Query the error log data of the instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/error-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Specifies the instance ID.
  --end_time
    required    string    body    End time. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.。
  --start_time
    required    string    body    Start date. The format is yyyy-mm-ddThh:mm:ssZ.
    where T refers to the start of a certain time; Z indicates the time zone offset. For example, the Beijing time offset is displayed as + 0800.
  --level
    optional    string    body    Log level. The default value is ALL.
  --limit
    optional    integer    body    Search mode. The default value is forwards. This parameter is used together with line_num to search forward or backward from line_num.
  --line_num
    optional    string    body    Sequence number of a single log line. This parameter is not required for the first query and is required for subsequent pagination query. You can obtain the value from the last query result. line_num should be between start_time and end_time.
  --search_type
    optional    string    body    Number of records on each page (query result). The value ranges from 1 to 100. If this parameter is left blank, the default value 10 is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListErrorlogForLts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListErrorlogForLts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "level": "value",
    "limit": 1,
    "line_num": "value",
    "search_type": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListErrorlogForLts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_log_list": [
    {
      "content": "Occur error when reading bytes from a network handler. Client actively closes the connection.",
      "level": "WARNING",
      "line_num": "1595659490239433658",
      "time": "2022-08-23T22:59:17Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

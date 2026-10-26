# ListErrorLogsNew

This API is used to query database error logs. (Compared with the original v3 API, the offset is modified to comply with the Huawei Cloud Service Open API Compliance Specifications 3.0.)

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/errorlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_date
    required    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format
     **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
     Only error logs generated within the last month can be queried.
  --start_date
    required    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format
     **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --level
    optional    string    query    Log level. The default value is **ALL**.
  --limit
    optional    integer    query    Number of records on a page. The value is **10** by default and can range from 1 to 100.
  --offset
    optional    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListErrorLogsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListErrorLogsNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListErrorLogsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_log_list": [
    {
      "content": "Slave I/O for channel '': error connecting to master 'rdsRepl@172.16.30.111:3306' - retry-time: 60  retries: 1, Error_code: 203",
      "level": "ERROR",
      "time": "2018-12-04T14:24:42"
    },
    {
      "content": "Slave I/O for channel '': error connecting to master 'rdsRepl@172.11.11.111:8081' - retry-time: 60  retries: 1, Error_code: 203",
      "level": "ERROR",
      "time": "2018-12-04T14:24:42"
    }
  ],
  "total_record": 2
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowLogs

This API is used to query the link of downloading logs. Logs generated within 30 days can be queried.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/logs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    Specifies the domain name to be queried, for example, **www.test1.com**.
  --end_time
    optional    integer    query    Query end time (excluding the end time point). The value is a timestamp in milliseconds at the top of an hour. The maximum time span between the start time and end time is 30 days. If this parameter is left empty, the start time plus one day is used by default.
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --page_number
    optional    integer    query    Specifies the number of the page to be queried. The value ranges from 1 to 65,535.
  --page_size
    optional    integer    query    Specifies the maximum number of records on each page. The value ranges from 1 to 10,000.
  --start_time
    optional    integer    query    Query start time. The value is a timestamp in milliseconds at the top of an hour. If this parameter is left empty, 00:00 of the current day is used by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowLogs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowLogs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "page_number": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Specifies the total number of records.
  logs.[N].domain_name
    string    Specifies the queried domain name.
  logs.[N].start_time
    integer    Specifies the query start time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  logs.[N].end_time
    integer    Specifies the query end time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  logs.[N].name
    string    Specifies the name of a log file.
  logs.[N].size
    integer    Specifies the size of a log file. Unit: byte.
  logs.[N].link
    string    Specifies the download link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logs": [
    {
      "domain_name": "www.example.com",
      "end_time": 1502380500000,
      "link": "www.xxxx.web",
      "name": "www.xxxx.com-2017080315",
      "size": 4096,
      "start_time": 1498838400000
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

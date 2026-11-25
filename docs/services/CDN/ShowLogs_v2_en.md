# ShowLogs

This API is used to query the log download link.
- You can query logs generated within the last 30 days.
- A single user can send a maximum of 20 requests per second to this API.
- The total request rate for this API cannot exceed 200 requests per second, or rate limiting will be triggered.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/logs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name.
    **Constraints**
    Only one domain name is supported, for example, **www.test1.com**.
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    optional    integer    query    **Definition**
    Query end time.
    **Constraints**
    N/A
    **Range**
    - The time range does not include the end time.
    - The maximum time span between the start time and end time is 30 days.
    - The time format must be an hourly-aligned timestamp in milliseconds.
    
    **Default Value**
    Start time plus one day
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID.
    > You can obtain the enterprise project ID by calling the **ListEnterpriseProject** API of EPS.
    
    **Constraints**
    - This parameter is valid only when the enterprise project function is enabled. It specifies the enterprise project to which the resource belongs.
    - This parameter is mandatory when you use an IAM user to call this API.
    
    **Range**
    **all**: all projects
    **Default Value**
    N/A
  --page_number
    optional    integer    query    **Definition**
    Page number for the query.
    **Constraints**
    N/A
    **Range**
    1-65535
    **Default Value**
    1
  --page_size
    optional    integer    query    **Definition**
    Number of records on a page.
    **Constraints**
    N/A
    **Range**
    1-10000
    **Default Value**
    10
  --start_time
    optional    integer    query    **Definition**
    Query start time.
    **Constraints**
    N/A
    **Range**
    The time format must be an hourly-aligned timestamp in milliseconds.
    **Default Value**
    00:00 on the current day
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowLogs/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowLogs/v2 --skeleton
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
hcloud CDN ShowLogs/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  logs.[N].domain_name
    string    Domain name.
  logs.[N].start_time
    integer    Query start time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  logs.[N].end_time
    integer    Query end time. The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  logs.[N].name
    string    Log file name.
  logs.[N].size
    integer    File size, in bytes.
  logs.[N].link
    string    Download link.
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

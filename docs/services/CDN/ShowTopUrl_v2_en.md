# ShowTopUrl

This API is used to query statistics for the top 100 URLs, including the breakdowns of traffic and request count metrics.
- You can query data within the past 90 days.
- The query time span cannot exceed 31 days.
- The start time and end time must be both specified. The time range is left-closed and right-open. For example, if the start time is 2021-10-24 00:00:00 and end time is 2021-10-25 00:00:00, the statistics in [2021-10-24 00:00:00, 2021-10-25 00:00:00) will be queried.
- The start time and end time must be timestamps in milliseconds. They must be 00:00:00. Otherwise, the query may return unexpected data.
- Traffic metrics are measured in bytes, and request metrics are measured in counts. You can query statistics of specific metrics for specific domain names.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/top-url`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    **Definition**
    Domain name list.
    > If no data is available for a domain name within the query period, no information about the domain name is returned.
    
    **Constraints**
    You can query only domain names that have been added to CDN.
    **Range**
    - **all** indicates that all domain names are queried.
    - Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**.
    **Default Value**
    N/A
  --end_time
    required    integer    query    **Definition**
    End timestamp of the query.
    **Constraints**
    The parameter must be a timestamp in milliseconds at 00:00:00.
    **Range**
    N/A
    **Default Value**
    N/A
  --start_time
    required    integer    query    **Definition**
    Start timestamp of the query.
    **Constraints**
    The parameter must be a timestamp in milliseconds at 00:00:00.
    **Range**
    N/A
    **Default Value**
    N/A
  --stat_type
    required    string    query    **Definition**
    - Metric type.
    **Constraints**
    N/A
    **Range**
    - **flux**: traffic
    - **req_num**: number of requests
    **Default Value**
    N/A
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
  --service_area
    optional    string    query    **Definition**
    Service area.
    **Constraints**
    N/A
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
    **Default Value**
    **global**: global
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowTopUrl/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowTopUrl/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowTopUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  service_area
    string    **Definition**
    Service area.
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    - **global**: global
  top_url_summary
    array    **Definition**
    Data details.
    **Range**
    N/A
  top_url_summary.end_time
    integer    **Definition**
    End timestamp of the query.
    **Range**
    N/A
  top_url_summary.start_time
    integer    **Definition**
    Start timestamp of the query.
    **Range**
    N/A
  top_url_summary.stat_type
    string    **Definition**
    Metric type.
    **Range**
    - **flux**: traffic
      - **req_num**: number of requests
  top_url_summary.url
    string    **Definition**
    URL name.
    **Range**
    N/A
  top_url_summary.value
    integer    **Definition**
    Value of the queried metric.
    **Range**
    If the value represents traffic volume, the unit is bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service_area": "string",
  "top_url_summary": [
    {
      "end_time": 0,
      "start_time": 0,
      "stat_type": "string",
      "url": "string",
      "value": 0
    }
  ]
}
```
### Error response example (HTTP default)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

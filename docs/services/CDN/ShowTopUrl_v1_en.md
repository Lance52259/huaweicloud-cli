# ShowTopUrl

- This API is used to query top 100 URLs.
- You can query data within the past 90 days.
- The query time span cannot exceed 31 days.
- The start time and end time must be both specified. For example, if the start time is 2021-10-24 00:00:00 and end time is 2021-10-25 00:00:00, the statistics in [2021-10-24 00:00:00, 2021-10-25 00:00:00) are queried.
- The start time and end time must be timestamps in milliseconds. They must be 00:00:00. Otherwise, the returned data may not be the expected data.
- Traffic metrics are measured by byte, and request metrics are measured by number of times. You can query statistics about specific domain names by specific metrics.
- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/statistics/top-url`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_name
    required    string    query    Domain name list. Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**. **all** indicates that all domain names are queried. If no data is available for a domain name within the query period, no information about the domain name is returned.
  --end_time
    required    integer    query    Specifies the query end time (timestamp, in milliseconds). The time information converted from the timestamp must be in the format of *XXXX-XX-XX 00:00:00*.
  --start_time
    required    integer    query    Specifies the query start time (timestamp, in milliseconds). The time information converted from the timestamp must be in the format of *XXXX-XX-XX 00:00:00*.
  --stat_type
    required    string    query    Specifies the statistics types. Possible values: **flux** (traffic) and **req_num** (total requests).
  --enterprise_project_id
    optional    string    query    Enterprise project that the resource belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --service_area
    optional    string    query    Possible values: **mainland_china** and **outside_mainland_china**. The default value is **global**.
```

## Examples

1. Run `hcloud CDN ShowTopUrl/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowTopUrl/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CDN ShowTopUrl/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  service_area
    string    Specifies the service area.
  top_url_summary.[N].url
    string    Specifies the URL name.
  top_url_summary.[N].value
    integer    Specifies the return value of a query. Traffic unit: byte.
  top_url_summary.[N].start_time
    integer    Specifies the query start time (timestamp).
  top_url_summary.[N].end_time
    integer    Specifies the query end time (timestamp).
  top_url_summary.[N].stat_type
    string    Specifies the statistics types. Possible values: **flux** (traffic) and **req_num** (total requests).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "service_area": "mainland",
  "top_url_summary": [
    {
      "end_time": 1511452799640,
      "start_time": 1511366400000,
      "stat_type": "req_num",
      "url": "www.test1.com",
      "value": 888
    },
    {
      "end_time": 1511452799640,
      "start_time": 1511366400000,
      "stat_type": "req_num",
      "url": "www.test2.com",
      "value": 666
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

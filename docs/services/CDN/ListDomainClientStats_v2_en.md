# ListDomainClientStats

This API is used to query daily client access details by domain name.
- You can query data within the past 90 days.
- The start time and end time must be both specified. The time range is left-closed and right-open. For example, if the start time is 2022-07-12 00:00:00 and end time is 2022-07-13 00:00:00, the statistics in [2022-07-12 00:00:00, 2022-07-13 00:00:00) will be queried.
- The time granularity for querying **uv** data can only be 5 minutes.
- For the **uv** query, both timestamps must be exact multiples of 5 minutes, such as 0, 5, 10, and 15 minutes past the hour. If the values are not exact multiples of 5 minutes, the query may return unexpected data.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/domain-client-stats`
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
    - Multiple domain names must be separated by commas (,). For example, **www.test1.com,www.test2.com**.
    
    **Default Value**
    N/A
  --end_time
    required    integer    query    **Definition**
    End timestamp of the query.
    **Constraints**
    Both the start time and end time must be specified. The start time is inclusive and the end time is exclusive during query.
    **Range**
    - If **interval** is set to **300** (5 minutes), set **end_time** to a multiple of 5 minutes past the hour, for example, 1631240100000 (2021-09-10 10:15:00).
    - If **interval** is set to **3600** (1 hour), set **end_time** to the top of an hour, for example, 1631239200000 (2021-09-10 10:00:00).
    - If **interval** is set to **86400** (1 day), set **end_time** to 00:00:00 in GMT+08:00, for example, 1631203200000 (2021-09-10 00:00:00).
    
    **Default Value**
    N/A
  --start_time
    required    integer    query    **Definition**
    Start timestamp of the query.
    **Constraints**
    Both the start time and end time must be specified. The start time is inclusive and the end time is exclusive during query.
    **Range**
    - If **interval** is set to **300** (5 minutes), set **start_time** to a multiple of 5 minutes past the hour, for example, 1631240100000 (2021-09-10 10:15:00).
    - If **interval** is set to **3600** (1 hour), set **start_time** to the top of an hour, for example, 1631239200000 (2021-09-10 10:00:00).
    - If **interval** is set to **86400** (1 day), set **start_time** to 00:00:00 in GMT+08:00, for example, 1631203200000 (2021-09-10 00:00:00).
    
    **Default Value**
    N/A
  --stat_type
    required    string    query    **Definition**
    Types of client access metrics.
    **Constraints**
    N/A
    **Range**
    - **uv**: number of IP addresses that access the acceleration domain name within a 5-minute interval. Multiple visits from the same IP address are counted only once.
    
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
    
    **Default Value**
    **mainland_china**: Chinese mainland
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListDomainClientStats/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListDomainClientStats/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "www.test1.com",
    "end_time": 1,
    "enterprise_project_id": "all",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "uv"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListDomainClientStats/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.[N].{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "domain_name": "www.test1.com",
      "uv": [
        100,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0
      ]
    },
    {
      "domain_name": "www.test2.com",
      "uv": [
        100,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0
      ]
    },
    {
      "domain_name": "www.test3.com",
      "uv": [
        100,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0,
        0
      ]
    }
  ],
  "service_area": "mainland_china"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

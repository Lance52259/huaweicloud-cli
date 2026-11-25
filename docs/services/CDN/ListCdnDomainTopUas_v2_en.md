# ListCdnDomainTopUas

This API is used to query statistics for the top user agents, including the breakdowns of traffic and request count metrics.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/top-uas`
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
    Metric type.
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
  --group_by
    optional    string    query    **Definition**
    Data grouping method.
    **Constraints**
    N/A
    **Range**
    **domain**: by domain name
    **Default Value**
    Data is not grouped by default.
  --include_ratio
    optional    boolean    query    **Definition**
    Whether percentage data is included.
    **Constraints**
    N/A
    **Range**
    - **true**: Percentage data is included.
    - **false**: Percentage data is not included.
    
    **Default Value**
    **false**: Percentage data is not included.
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

Run `hcloud CDN ListCdnDomainTopUas/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListCdnDomainTopUas/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "www.test1.com",
    "end_time": 1,
    "enterprise_project_id": "all",
    "group_by": "domain",
    "include_ratio": true,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "flux"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListCdnDomainTopUas/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  top_ua_summary.[N].ua
    string    User agent value.
  top_ua_summary.[N].value
    integer    **Definition**
    Value of the queried metric.
    **Range**
    If the value represents traffic volume, the unit is bytes.
  top_ua_summary.[N].ratio
    number    **Definition**
    Proportion of the traffic (or number of requests) from this user agent to the total traffic (or number of requests) in this query.
    **Range**
    The value is accurate to four decimal places.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_ua_summary": [
    {
      "ratio": 0.13,
      "ua": "Dalvik/2.1.0 (Linux; U; Android 10.0; MYA-AL10 Build/Maginc-2932)",
      "value": 13000
    },
    {
      "ratio": 0.12,
      "ua": "Dalvik/2.1.0 (Linux; U; Android 10.0; MYA-AL10 Build/Maginc-4257)",
      "value": 12000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

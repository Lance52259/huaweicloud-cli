# ShowBandwidthCalc

- This API is used to query peak bandwidth data of a domain name.

- You can query data within the past 90 days.

- The query time span cannot exceed 31 days.

- If the start time is 2022-10-24 00:00:00 and end time is 2022-10-25 00:00:00, the statistics in [2022-10-24 00:00:00, 2022-10-25 00:00:00) are queried.

- The start time and end time must be timestamps in milliseconds. They must be both specified.

- Unit: byte for traffic-related metrics, bit/s for bandwidth-related metrics and peak bandwidth-related metrics, and number of times for request quantity and status code-related metrics. You can query statistics about specific domain names by specific metrics.

- A single tenant can call this API twice per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/bandwidth-calc`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --calc_type
    required    string    query    Query type. Currently, **bw_95** (95th percentile bandwidth), **bw_peak** (average daily peak bandwidth), and **bw_95_average** (average daily 95th percentile bandwidth) are supported.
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
    This parameter is invalid when origin pull metrics are queried.
    **Range**
    - **mainland_china**: Chinese mainland
    - **outside_mainland_china**: outside the Chinese mainland
    **Default Value**
    - mainland_china
```

## Examples

1. Run `hcloud CDN ShowBandwidthCalc/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowBandwidthCalc/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "calc_type": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "service_area": "value",
    "start_time": 1
  }
}
```

```bash
hcloud CDN ShowBandwidthCalc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bandwidth_calc
    object    95th percentile bandwidth and average daily peak bandwidth information.
  bandwidth_calc.{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_calc": {
    "{*}": {}
  }
}
```
### Error response example (HTTP 400)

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

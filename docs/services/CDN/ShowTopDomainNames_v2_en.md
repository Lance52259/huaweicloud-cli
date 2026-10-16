# ShowTopDomainNames

- This API is used to query top domain names.

- You can query data within the past 90 days.

- The query time span cannot exceed one day.

- The start time and end time must be both specified. For example, if the start time is 2022-10-24 00:00:00 and end time is 2022-10-25 00:00:00, the statistics in [2022-10-24 00:00:00, 2022-10-25 00:00:00) are queried.

- The start time and end time must be timestamps in milliseconds at the top of an hour.

- Unit: byte for traffic-related metrics, bit/s for bandwidth-related metrics, and number of times for request quantity and status code-related metrics. You can query statistics about specific domain names by specific metrics.

- A single tenant can call this API five times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1/cdn/statistics/top-domain-names`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    required    integer    query    - End timestamp of the query, which must be at the top of an hour.
    - If **interval** is set to **3600**, set **end_time** to the top of an hour, for example, **1631325600000** (2021-09-11 10:00:00).
    - If **interval** is set to **86400**, set **end_time** to 00:00:00 GTM+08:00, for example, **1631376000000** (2021-09-12 00:00:00).
  --start_time
    required    integer    query    - Start timestamp of the query, which must be at the top of an hour.
    - If **interval** is set to **3600**, set **start_time** to the top of an hour, for example, **1631239200000** (2021-09-10 10:00:00).
    - If **interval** is set to **86400**, set **start_time** to 00:00:00 GTM+08:00, for example, **1631203200000** (2021-09-10 00:00:00).
  --stat_type
    required    string    query    - Statistics type.
    - Currently, only **bw** (bandwidth), **flux** (traffic), and **req_num** (total number of requests) are supported.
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
  --limit
    optional    integer    query    **Definition**
    Number of top domain names to be queried.
    **Constraints**
    N/A
    **Range**
    0-500
    **Default Value**
    20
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

1. Run `hcloud CDN ShowTopDomainNames/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowTopDomainNames/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN ShowTopDomainNames/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  top_domain_names
    array    Top domain name information.
  top_domain_names.{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "top_domain_names": [
    {
      "{*}": {}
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

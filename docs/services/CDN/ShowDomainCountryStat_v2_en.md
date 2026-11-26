# ShowDomainCountryStat

This API is used to query domain name statistics by country.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/statistics/domain-country-stats`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    query    **Definition**
    Type of data to be queried.
    **Constraints**
    N/A
    **Range**
    - **summary**: summary data
    - **detail**: detailed data
    
    **Default Value**
    N/A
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
    - Network resource consumption statistics:
      - **bw**: bandwidth
      - **flux**: traffic
    - Access statistics:
      - **req_num**: number of requests
    - HTTP status code statistics (composite metrics):
      - **http_code_2xx**: status codes 2*xx*
      - **http_code_3xx**: status codes 3*xx*
      - **http_code_4xx**: status codes 4*xx*
      - **http_code_5xx**: status codes 5*xx*
      - **status_code_2xx**: details of status codes 2*xx*
      - **status_code_3xx**: details of status codes 3*xx*
      - **status_code_4xx**: details of status codes 4*xx*
      - **status_code_5xx**: details of status codes 5*xx*
    
    **Default Value**
    N/A
  --country
    optional    string    query    **Definition**
    Country and region codes.
    **Constraints**
    - Do not pass this parameter when carrier statistics are queried.
    - Do not pass this parameter when top URL (top_url) statistics are queried.
    - Set this parameter to **cn** (China) when regional statistics are queried.
    
    **Range**
    - Multiple values must be separated with commas (,).
    - **all** indicates all options. For details, see the appendix.
    
    **Default Value**
    N/A
  --group_by
    optional    string    query    **Definition**
    Data grouping method.
    **Constraints**
    N/A
    **Range**
    - Multiple values must be separated with commas (,).
    - **domain**: by domain name
    - **country**: by country and region
    - **province**: by province
    - **isp**: by carrier
    
    **Default Value**
    Data is not grouped by default.
  --user_domain_id
    optional    string    query    **Definition**
    Domain ID of the account to which the domain name belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowDomainCountryStat/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowDomainCountryStat/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "action": "value",
    "country": "cn",
    "domain_name": "www.test1.com",
    "end_time": 1,
    "group_by": "domain,country",
    "start_time": 1,
    "stat_type": "value",
    "user_domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowDomainCountryStat/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  action
    string    **Definition**
    Type of data to be queried.
    > Summary or detailed data
    
    **Range**
    - **summary**: summary data
    - **detail**: detailed data
  start_time
    integer    **Definition**
    Query start time.
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  end_time
    integer    **Definition**
    Query end time.
    **Range**
    The value is the number of milliseconds since the UNIX epoch (Jan 1, 1970).
  stat_type
    string    **Definition**
    Metric type.
    **Range**
    - **flux**: traffic
    - **req_num**: number of requests
  result.{*}
    object    **Definition**
    Data organized using the specified grouping method.
    **Range**
    - **domain**: by domain name
    - **country**: by country and region
    - **province**: by province
    - **isp**: by carrier
    
    **Default Value**
    Data is not grouped by default.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action": "summary",
  "end_time": 1762531200000,
  "result": {
    "cn": [
      {
        "flux": 133126000000
      }
    ],
    "de": [
      {
        "flux": 140629000000
      }
    ],
    "qita": [
      {
        "flux": 149751000000
      }
    ],
    "ru": [
      {
        "flux": 135777000000
      }
    ]
  },
  "start_time": 1762444800000,
  "stat_type": "flux"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

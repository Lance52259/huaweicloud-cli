# ShowDomainItemLocationDetails

- Data of the past 90 days can be queried.
 - The query time span is 7 days.

 - Up to 100 domain names can be queried.

 - The start time and end time must be both specified.

 - The start time and end time must be timestamps in milliseconds. Only exact 5-minute intervals are allowed, for example, 0 minutes, 5 minutes, 10 minutes, and 15 minutes. If the values are not exact 5-minute intervals, the returned data may not be the expected data.

 - The start time is used to generate the query time segment. For example, if the start time is **2019-01-24 20:15:00**, the query time segment is [20:15:00,20:20:00). The end time can be later than 20:20:00.

 - Unit: byte for traffic-related metrics, bit/s for bandwidth-related metrics, and number of times for request quantity.

 - You can query statistics about specific domain names and details about specific metrics.

 - If multiple domain names are passed, the data of each domain name is returned separately.

 - You can query statistics by region and carrier, except content retrieval statistics.

 - You can query up to 10 metrics each time.

 - This API is not applicable to domain names whose service area is outside the Chinese mainland.

- Service: CDN (CDN)
- API Version: v1
- Request: `GET /v1.0/cdn/statistics/domain-item-location-details`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    query    Domain name list. Use commas (,) to separate multiple domain names, for example, **www.test1.com,www.test2.com**. **all** indicates that all domain names are queried. If no data is available for a domain name within the query period, no information about the domain name is returned.
  --end_time
    required    integer    query    Specifies the query end time (timestamp). Only exact 5-minute intervals are allowed.
  --isp
    required    string    query    Specifies the carrier list. Carriers are separated by commas (,). The value **all** indicates that all carriers are queried.
  --region
    required    string    query    Specifies the region list. Regions are separated by commas (,). The value **all** indicates that all regions are queried.
  --start_time
    required    integer    query    Specifies the query start time (timestamp). Only exact 5-minute intervals are allowed.
  --stat_type
    required    string    query    Specifies the metric types.
    Network resource consumption: **bw** (bandwidth), **flux** (traffic), **ipv6_bw** (IPv6 bandwidth), **ipv6_flux** (IPv6 traffic), **https_bw** (HTTPS bandwidth), **https_flux** (HTTPS traffic).
    User access: **req_num** (total number of requests), **hit_num** (number of hits), **req_time** (request duration).
    HTTP status code statistics (one or more types can be returned):
    **http_code_2xx** (status codes 2xx)
    **http_code_3xx** (status codes 3xx)
    **http_code_4xx** (status codes 4xx)
    **http_code_5xx** (status codes 5xx)
  --enterprise_project_id
    optional    string    query    ID of the enterprise project to which the resource belongs. This parameter is valid only when the enterprise project function is enabled. If this parameter is not specified, the default project is queried. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowDomainItemLocationDetails/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowDomainItemLocationDetails/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "isp": "value",
    "region": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowDomainItemLocationDetails/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  domain_item_location_details.start_time
    integer    Specifies the time when data collection starts (timestamp). The time may be different from the request time.
  domain_item_location_details.end_time
    integer    Specifies the time when data collection ends (timestamp). The time may be different from the request time.
  domain_item_location_details.stat_type
    string    Specifies the metric type.
  domain_item_location_details.domains.[N].domain_name
    string    Specifies the domain name.
  domain_item_location_details.domains.[N].region_isp_details.[N].{*}
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_item_location_details": {
    "domains": [
      {
        "domain_name": "www.test1.com",
        "region_isp_details": [
          {
            "flux": [
              1,
              2,
              3,
              4,
              5,
              6,
              7,
              8,
              9,
              10,
              11,
              12
            ],
            "isp": "dianxin",
            "region": "sichuan"
          },
          {
            "flux": [
              1,
              2,
              3,
              4,
              5,
              6,
              7,
              8,
              9,
              10,
              11,
              12
            ],
            "isp": "dianxin",
            "region": "guizhou"
          }
        ]
      },
      {
        "domain_name": "www.test2.com",
        "region_isp_details": [
          {
            "flux": [
              1,
              2,
              3,
              4,
              5,
              6,
              7,
              8,
              9,
              10,
              11,
              12
            ],
            "isp": "dianxin",
            "region": "sichuan"
          },
          {
            "flux": [
              1,
              2,
              3,
              4,
              5,
              6,
              7,
              8,
              9,
              10,
              11,
              12
            ],
            "isp": "dianxin",
            "region": "guizhou"
          }
        ]
      }
    ],
    "end_time": 1515999600000,
    "start_time": 1515996000000,
    "stat_type": "flux"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

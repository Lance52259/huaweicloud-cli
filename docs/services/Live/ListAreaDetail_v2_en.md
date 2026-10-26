# ListAreaDetail

Queries detailed live streaming data by region.

If no domain name is specified, the detailed data of all streaming domain names of the tenant is queried.

When tenant-level data is queried, the **app** and **stream** parameters do not take effect.

The maximum query time span is one day. You can query data over the past 90 days.

The data of the current day can be queried. The data delay is less than five minutes.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/area/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory when AK/SK-based authentication is used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --area
    required    array<string>    query    Huawei Cloud region to be queried. Options:
    - CN: the Chinese mainland
    - AP1: Asia-Pacific 1
    - AP2: Asia-Pacific 2
    - AP3: Asia Pacific 3
    - MEAA: Middle East and Africa
    - SA: South America
    - EU: Europe
    - ALL: all regions
    
    The result of the Chinese mainland is the Chinese name of the province or municipality, for example, Guangdong and Shanghai.
    For the mapping between Huawei Cloud regions outside China and regions/countries, see [Region/Country Code Mapping Table](https://support.huaweicloud.com/intl/en-us/api-live/live_03_0049.html).
  --end_time
    required    string    query    Queries end time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data over the past 90 days.
  --metric
    required    string    query    Metric. Possible values:
    - bandwidth: bandwidth
    - traffic: traffic
    - player: number of viewers
  --start_time
    required    string    query    Queries start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data over the past 90 days.
  --app
    optional    string    query    App to be queried.
  --interval
    optional    integer    query    Interval for querying data. The value can be 300 (default value), 3600, or 86,400. If this parameter is left empty, the default value **300** is used.
    
    If the value of **metric** is **player** (number of viewers), the value of **interval** will be defaulted to 60 seconds.
  --isp
    optional    array<string>    query    Carrier list. Possible values:
    - CMCC: China Mobile
    - CTCC: China Telecom
    - CUCC: China Unicom
    - OTHER: other carriers
    
    If this parameter is not specified, information about all carriers is queried.
  --play_domains
    optional    array<string>    query    List of streaming domain names to be queried. A maximum of 100 domain names can be queried.
  --protocol
    optional    string    query    Request protocol. Possible values:
    - flv
    - hls
  --stream
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListAreaDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListAreaDetail/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "area": [
      "value1"
    ],
    "end_time": "value",
    "interval": 1,
    "isp": [
      "value1"
    ],
    "metric": "value",
    "play_domains": [
      "value1"
    ],
    "protocol": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListAreaDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].area
    string    Name of a charging region, for example, CN.
  data_list.[N].summary.[N].time
    string    Sampling time (UTC), which complies with the ISO 8601 standard. The format is YYYY-MM-DDThh:mm:ssZ.
  data_list.[N].summary.[N].value
    integer    Value of the specified metric at the time specified by the timestamp.
  data_list.[N].detail.[N].name
    string    Name of a province, region, or country in a Huawei Cloud region.
    
    The result of the Chinese mainland is the Chinese name of the province or municipality, for example, Guangdong and Shanghai.
    For the mapping between Huawei Cloud regions outside China and regions/countries, see [Region/Country Code Mapping Table](https://support.huaweicloud.com/intl/en-us/api-live/live_03_0049.html).
  data_list.[N].detail.[N].data.[N].time
    string    Sampling time (UTC), which complies with the ISO 8601 standard. The format is YYYY-MM-DDThh:mm:ssZ.
  data_list.[N].detail.[N].data.[N].value
    integer    Value of the specified metric at the time specified by the timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "area": "AP2",
      "detail": [
        {
          "data": [
            {
              "time": "2021-12-20T07:00:00Z",
              "value": 223
            },
            {
              "time": "2021-12-20T09:05:00Z",
              "value": 123
            }
          ],
          "name": "TH"
        },
        {
          "data": [
            {
              "time": "2021-12-20T07:00:00Z",
              "value": 123
            },
            {
              "time": "2021-12-20T09:05:00Z",
              "value": 223
            }
          ],
          "name": "PH"
        }
      ],
      "summary": [
        {
          "time": "2021-12-20T07:00:00Z",
          "value": 323
        },
        {
          "time": "2021-12-20T09:05:00Z",
          "value": 325
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: play_domains"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListBandwidthDetail

Queries bandwidth utilization of streaming domain names.

If no domain name is specified, the bandwidth data of all streaming domain names of the tenant is queried.

When tenant-level bandwidth data is queried, the **app** and **stream** parameters do not take effect.

The maximum query time span is 31 days. You can query data over the past one year.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/bandwidth/detail`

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
  --app
    optional    string    query    Application name.
  --country
    optional    array<string>    query    Country and region list. For details, see [Country/Region Name Abbreviations](https://support.huaweicloud.com/intl/en-us/api-live/vod_08_0172.html). If this parameter is left empty, all countries and regions are queried.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
  --interval
    optional    integer    query    Interval for querying data. The value can be 300s (default value), 3600s, or 86,400s. If this parameter is not set, the default value 300s is used.
  --ip_type
    optional    string    query    IP type. The options are:
     - **v4**: IPv4
     - **v6**: IPv6
    
    If this parameter is left empty, the data for all IP types will be queried.
    
    This parameter only takes effect for data after January 30, 2026.
  --isp
    optional    array<string>    query    Carrier list. Possible values:
    - CMCC: China Mobile
    - CTCC: China Telecom
    - CUCC: China Unicom
    - OTHER: other carriers
    
    If this parameter is not specified, information about all carriers is queried.
  --play_domains
    optional    array<string>    query    Streaming domain name list. Up to 100 domain names can be queried. Separate domain names with commas (,).
  --protocol
    optional    string    query    Request protocol.
  --region
    optional    array<string>    query    Region list. For details about the value, see [Abbreviations for Provinces](https://support.huaweicloud.com/intl/en-us/api-live/live_03_0043.html). If this parameter is not set, all regions are queried.
  --service_type
    optional    string    query    Specifies the service whose data is to be queried. Options:
    - Live: queries data of Live
    - LLL: queries data of Low Latency Live
    - ALL: queries data of Live and Low Latency Live
    If this parameter is not specified, data of both Live and Low Latency Live is queried.
    This parameter is valid only for data generated after December 15, 2022.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is 31 days. You can query data over the past one year.
    
    If this parameter is left empty, data over the past seven days is queried by default.
  --stream
    optional    string    query    Stream name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListBandwidthDetail/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListBandwidthDetail/v2 --skeleton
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
    "country": [
      "value1"
    ],
    "end_time": "value",
    "interval": 1,
    "ip_type": "value",
    "isp": [
      "value1"
    ],
    "play_domains": [
      "value1"
    ],
    "protocol": "value",
    "region": [
      "value1"
    ],
    "service_type": "value",
    "start_time": "value",
    "stream": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListBandwidthDetail/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].value
    integer    Bandwidth, in bit/s
  data_list.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "time": "2020-06-04T07:00:00Z",
      "value": 0
    },
    {
      "time": "2020-06-04T07:05:00Z",
      "value": 325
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

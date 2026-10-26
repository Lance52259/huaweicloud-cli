# ListQueryHttpCode

Queries HTTP status codes for pulling live streams.

HTTP status codes of a domain name in 1 minute will be returned.

The maximum query time span is 24 hours. You can query data over the past seven days.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/httpcodes`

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
  --play_domains
    required    array<string>    query    Streaming domain name list. Up to 100 domain names can be queried. Separate domain names with commas (,).
  --code
    optional    array<string>    query    Status code
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.
    
    If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
    
    The maximum query time span is one day. You can query data over the past seven days.
  --isp
    optional    array<string>    query    Carrier list. Possible values:
    - CMCC: China Mobile
    - CTCC: China Telecom
    - CUCC: China Unicom
    - OTHER: other carriers
    
    If this parameter is not specified, information about all carriers is queried.
  --region
    optional    array<string>    query    Region list. For details about the value, see [Abbreviations for Provinces](https://support.huaweicloud.com/intl/en-us/api-live/live_03_0043.html). If this parameter is not set, all regions are queried.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. If this parameter is left blank, data of the last hour is queried by default.
    
    The maximum query time span is one day. You can query data over the past seven days.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListQueryHttpCode/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListQueryHttpCode/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": [
      "value1"
    ],
    "end_time": "value",
    "isp": [
      "value1"
    ],
    "play_domains": [
      "value1"
    ],
    "region": [
      "value1"
    ],
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListQueryHttpCode/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_series.[N].http_codes.[N].code
    integer    Status code
  data_series.[N].http_codes.[N].count
    integer    Number of times a status code is displayed
  data_series.[N].http_codes.[N].proportion
    number    Percentage of the status code at the corresponding time point. A maximum of four decimal places are allowed.
  data_series.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_series": [
    {
      "http_codes": [
        {
          "code": 200,
          "count": 750,
          "proportion": 0.5211
        },
        {
          "code": 400,
          "count": 650,
          "proportion": 0.4789
        }
      ],
      "time": "2020-06-04T07:00:00Z"
    },
    {
      "http_codes": [
        {
          "code": 200,
          "count": 1000,
          "proportion": 1
        },
        {
          "code": 400,
          "count": 0,
          "proportion": 0
        }
      ],
      "time": "2020-06-04T07:01:00Z"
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

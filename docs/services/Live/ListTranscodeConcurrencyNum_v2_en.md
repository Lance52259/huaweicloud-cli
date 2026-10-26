# ListTranscodeConcurrencyNum

Queries the number of transcoded streams of ingest domain names. After a time point and granularity are specified, the number of transcoded streams is returned.
The maximum query time span is one day. You can query data from the past 90 days, and the data delay is 5 minutes.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/transcode/concurrency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Project-Id
    optional    string    header    Project ID, which is the same as that used in the URI. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when a request is sent. This parameter is mandatory for AK/SK authentication.
  --publish_domains
    required    array<string>    query    Ingest domain name list. Up to 100 domain names can be queried. Separate domain names with commas (,).
    
    If multiple domain names are queried, the combined data of multiple domain names will be returned.
  --app
    optional    string    query    Application name.
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data from the past 90 days.
    
    If this parameter is not specified, the current time will be used by default. The end time must be later than the start time.
  --interval
    optional    integer    query    Time granularity for querying data. The value can be 60s, 300s (default value), or 3,600s. If this parameter is not set, the default value 300s is used.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time).
    
    The format is YYYY-MM-DDThh:mm:ssZ. The maximum query time span is one day. You can query data from the past 90 days.
    
    If this parameter is left empty, data from the past one day is queried by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListTranscodeConcurrencyNum/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListTranscodeConcurrencyNum/v2 --skeleton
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
    "end_time": "value",
    "interval": 1,
    "publish_domains": [
      "value1"
    ],
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListTranscodeConcurrencyNum/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data_list.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  data_list.[N].value
    integer    Number of transcoded streams.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "time": "2024-10-10T10:00:00Z",
      "value": 1000
    },
    {
      "time": "2024-10-10T10:00:00Z",
      "value": 1000
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domains"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

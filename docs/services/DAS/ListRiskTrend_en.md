# ListRiskTrend

Querying Resource Risk Instance Risk Trends

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/risk-trend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --datastore_type
    required    string    query    Database type
  --end_at
    required    integer    query    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --metric_code
    required    string    query    metric code
  --start_at
    required    integer    query    Start time, which is in the format of unix_timestamp. The unit is millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListRiskTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListRiskTrend --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "datastore_type": "value",
    "end_at": 1,
    "metric_code": "value",
    "start_at": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListRiskTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_code
    string    metric code
  metric.series.[N]
    array<number>    number
  metric.timestamps.[N]
    array<integer>    Timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric": {
    "series": [
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1,
      1
    ],
    "timestamps": [
      1736402220,
      1736402280,
      1736402340,
      1736402400,
      1736402460,
      1736402520,
      1736402580,
      1736402640,
      1736402700,
      1736402760,
      1736402820,
      1736402880,
      1736402940,
      1736403000,
      1736403060,
      1736403120,
      1736403180,
      1736403240,
      1736403300,
      1736403360,
      1736403420,
      1736403480,
      1736403540,
      1736403600,
      1736403660,
      1736403720,
      1736403780,
      1736403840
    ]
  },
  "metric_code": "sys001_cpu_usage"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

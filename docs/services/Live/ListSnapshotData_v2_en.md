# ListSnapshotData

Queries the number of snapshots per hour.

The maximum query time span is 31 days. You can query data over the past one year.

- Service: Live (Live)
- API Version: v2
- Request: `GET /v2/{{project_id}}/stats/snapshot`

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
  --end_time
    optional    string    query    End time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.The value will be rounded to the nearest hour. For example, if this parameter is set to 2020-08-18T08:20:40Z, the actual query end time will be 2020-08-18T08:00:00Z.If this parameter is left blank, the current time is used by default. The end time must be later than the start time.
  --publish_domain
    optional    string    query    Ingest domain name.
  --start_time
    optional    string    query    Start time. The format must comply with the ISO 8601 standard (UTC time) and is YYYY-MM-DDThh:mm:ssZ.The value will be rounded to the nearest hour. For example, if this parameter is set to 2020-08-18T07:20:40Z, the actual query start time will be 2020-08-18T07:00:00Z.If this parameter is left empty, data over the past 24 hours is queried by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListSnapshotData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListSnapshotData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "publish_domain": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListSnapshotData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  snapshot_list.[N].count
    integer    Total number of snapshots per hour
  snapshot_list.[N].time
    string    Sampling time. The format must comply with the ISO 8601 standard (UTC time). The format is YYYY-MM-DDThh:mm:ssZ.
  total
    integer    Total number of snapshots in a specified time range
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "snapshot_list": [
    {
      "count": 25,
      "time": "2020-08-18T07:00:00Z"
    },
    {
      "count": 50,
      "time": "2020-08-18T08:00:00Z"
    }
  ],
  "total": 75
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Invalid request parameter: publish_domain"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListRiskItems

Querying Resource Risk Instance Risk Items

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/get-risk-items`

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
  --limit
    optional    integer    query    limit. default 20
  --offset
    optional    integer    query    The offset for starting the query, default is 0.
  --page
    optional    integer    query    Page number, default is 1; to be deprecated, not recommended for use. If both page and offset are present, use offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListRiskItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListRiskItems --skeleton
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
    "limit": 1,
    "offset": 1,
    "page": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListRiskItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datastore_type
    string    Database type
  items.[N].metric_code
    string    metric code
  items.[N].threshold
    number    threshold
  items.[N].unit
    string    unit
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastore_type": "mysql",
  "items": [
    {
      "metric_code": "sys001_cpu_usage",
      "threshold": 86,
      "unit": "%"
    },
    {
      "metric_code": "sys044_sell_disk_usage",
      "threshold": 7,
      "unit": "%"
    },
    {
      "metric_code": "sys010_mem_usage",
      "threshold": 10,
      "unit": "%"
    },
    {
      "metric_code": "rds098_replication_delay",
      "threshold": 0,
      "unit": "s"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

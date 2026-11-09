# ListTableHistograms

This API is used to query a table histogram.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/histograms`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --table_id
    required    string    path    Table ID.
  --workspace_id
    required    string    path    Workspace ID.
  --query
    required    string    body    Retrieval query criteria. For details about the syntax, see the help documentation.
  --from
    optional    integer    body    Timestamp, in ms.
  --to
    optional    integer    body    Timestamp, in ms.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListTableHistograms/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListTableHistograms/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "from": 0,
    "query": "* | select id, count",
    "to": 0
  },
  "path": {
    "project_id": "value",
    "table_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListTableHistograms/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  histograms.[N].count
    integer    Total number.
  histograms.[N].from
    integer    Timestamp, in ms.
  histograms.[N].to
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histograms": [
    {
      "count": 0,
      "from": 1768459180000,
      "to": 1768459200000
    },
    {
      "count": 0,
      "from": 1768459200000,
      "to": 1768459220000
    },
    {
      "count": 0,
      "from": 1768459220000,
      "to": 1768459240000
    },
    {
      "count": 0,
      "from": 1768459240000,
      "to": 1768459260000
    },
    {
      "count": 0,
      "from": 1768459260000,
      "to": 1768459280000
    },
    {
      "count": 0,
      "from": 1768459280000,
      "to": 1768459300000
    },
    {
      "count": 0,
      "from": 1768459300000,
      "to": 1768459320000
    },
    {
      "count": 0,
      "from": 1768459320000,
      "to": 1768459340000
    },
    {
      "count": 0,
      "from": 1768459340000,
      "to": 1768459360000
    },
    {
      "count": 0,
      "from": 1768459360000,
      "to": 1768459380000
    },
    {
      "count": 0,
      "from": 1768459380000,
      "to": 1768459400000
    },
    {
      "count": 0,
      "from": 1768459400000,
      "to": 1768459420000
    },
    {
      "count": 0,
      "from": 1768459420000,
      "to": 1768459440000
    },
    {
      "count": 0,
      "from": 1768459440000,
      "to": 1768459460000
    },
    {
      "count": 0,
      "from": 1768459460000,
      "to": 1768459480000
    },
    {
      "count": 0,
      "from": 1768459480000,
      "to": 1768459500000
    },
    {
      "count": 0,
      "from": 1768459500000,
      "to": 1768459520000
    },
    {
      "count": 0,
      "from": 1768459520000,
      "to": 1768459540000
    },
    {
      "count": 0,
      "from": 1768459540000,
      "to": 1768459560000
    },
    {
      "count": 0,
      "from": 1768459560000,
      "to": 1768459580000
    },
    {
      "count": 0,
      "from": 1768459580000,
      "to": 1768459600000
    },
    {
      "count": 0,
      "from": 1768459600000,
      "to": 1768459620000
    },
    {
      "count": 0,
      "from": 1768459620000,
      "to": 1768459640000
    },
    {
      "count": 0,
      "from": 1768459640000,
      "to": 1768459660000
    },
    {
      "count": 0,
      "from": 1768459660000,
      "to": 1768459680000
    },
    {
      "count": 0,
      "from": 1768459680000,
      "to": 1768459700000
    },
    {
      "count": 0,
      "from": 1768459700000,
      "to": 1768459720000
    },
    {
      "count": 0,
      "from": 1768459720000,
      "to": 1768459740000
    },
    {
      "count": 0,
      "from": 1768459740000,
      "to": 1768459760000
    },
    {
      "count": 0,
      "from": 1768459760000,
      "to": 1768459780000
    },
    {
      "count": 0,
      "from": 1768459780000,
      "to": 1768459800000
    },
    {
      "count": 0,
      "from": 1768459800000,
      "to": 1768459820000
    },
    {
      "count": 0,
      "from": 1768459820000,
      "to": 1768459840000
    },
    {
      "count": 0,
      "from": 1768459840000,
      "to": 1768459860000
    },
    {
      "count": 0,
      "from": 1768459860000,
      "to": 1768459880000
    },
    {
      "count": 0,
      "from": 1768459880000,
      "to": 1768459900000
    },
    {
      "count": 0,
      "from": 1768459900000,
      "to": 1768459920000
    },
    {
      "count": 0,
      "from": 1768459920000,
      "to": 1768459940000
    },
    {
      "count": 0,
      "from": 1768459940000,
      "to": 1768459960000
    },
    {
      "count": 0,
      "from": 1768459960000,
      "to": 1768459980000
    },
    {
      "count": 0,
      "from": 1768459980000,
      "to": 1768460000000
    },
    {
      "count": 0,
      "from": 1768460000000,
      "to": 1768460020000
    },
    {
      "count": 0,
      "from": 1768460020000,
      "to": 1768460040000
    },
    {
      "count": 0,
      "from": 1768460040000,
      "to": 1768460060000
    },
    {
      "count": 0,
      "from": 1768460060000,
      "to": 1768460080000
    },
    {
      "count": 0,
      "from": 1768460080000,
      "to": 1768460100000
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

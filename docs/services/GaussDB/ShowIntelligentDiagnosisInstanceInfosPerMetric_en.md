# ShowIntelligentDiagnosisInstanceInfosPerMetric

This API is used to abnormal instance information by a specific metric.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/diagnosis-instance-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --limit
    required    integer    query    Number of records returned by a query. The default value is **100**. The value must be a positive integer ranging from **1** to **100**.
  --metric_name
    required    string    query    Metric name.
  --offset
    required    integer    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "metric_name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowIntelligentDiagnosisInstanceInfosPerMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of abnormal instances queried by the current metric.
  instance_infos.[N].instance_id
    string    Instance ID.
  instance_infos.[N].master_node_id
    string    Primary node ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_infos": [
    {
      "instance_id": "6206d5be05914703938ff9dfe5c07d34in07",
      "master_node_id": "7fe925aa8bab4cc9bac3990a94386c29no07"
    },
    {
      "instance_id": "cbdb32e08f0440158c4f2998dbf69b14in07",
      "master_node_id": "3e90e7b99b964dca9704b3af903fcb41no07"
    },
    {
      "instance_id": "325af119c2ca4e77b1deb4810a9b921bin07",
      "master_node_id": "f4dfb362039a45818e59416abc9a5ca6no07"
    },
    {
      "instance_id": "9e8b52a5b6e84f4a9e4db01235b1c770in07",
      "master_node_id": "408666cd6f104133ad0685b722f88cffno07"
    },
    {
      "instance_id": "5814254f12f74d16bd0a93885b00867fin07",
      "master_node_id": "637d96ffbf6745ff835445fe87d08fc5no07"
    },
    {
      "instance_id": "d0da4882ebdf44bd9d3f1edf9b0bd4a2in07",
      "master_node_id": "7a670f4ecdf14db5a4b5df737b0911a5no07"
    }
  ],
  "total_count": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateSpaceAnalysisTask

This API is used to create a space analysis task, for example, triggering re-analysis. MySQL and GaussDB(for MySQL) are supported.

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/space-analysis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --datastore_type
    required    string    body    Engine type
  --operate
    required    string    body    Operation type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateSpaceAnalysisTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateSpaceAnalysisTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore_type": "MySQL",
    "operate": "reanalysis"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CreateSpaceAnalysisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  execution_time
    integer    Execution time, expressed in the form of a timestamp in milliseconds.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "execution_time": 1615358657378
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

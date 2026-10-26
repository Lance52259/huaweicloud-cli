# ListWorkflow

This API is used to query a function flow.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project
    optional    string    query    Enterprise project ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The default value is 200.
    
    A value greater than 200 will be taken as 200.
  --mode
    optional    string    query    Flow type. Options:
    - NORMAL
    - EXPRESS
  --offset
    optional    integer    query    Offset of pagination. The default value is 0.
    A value less than 0 will be taken as 0.
  --workflow_name
    optional    string    query    Flow name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListWorkflow --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListWorkflow --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project": "value",
    "limit": 1,
    "mode": "value",
    "offset": 1,
    "workflow_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListWorkflow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of objects that meet the query conditions.
  size
    integer    Size of the returned objects.
  workflows.[N].enable_stream_response
    boolean    Whether the function stream returns streaming data
  workflows.[N].id
    string    Unique flow ID.
  workflows.[N].workflow_urn
    string    Flow URN. Format:urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>Currently, package and version can only be set to default and latest, respectively.
  workflows.[N].name
    string    Flow name.
  workflows.[N].description
    string    Flow description.
  workflows.[N].created_time
    string    Flow creation time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  workflows.[N].updated_time
    string    Flow modification time (UTC), in the format yyyy-MM-ddTHH:mm:ssZ.
  workflows.[N].created_by
    string    Flow creator.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

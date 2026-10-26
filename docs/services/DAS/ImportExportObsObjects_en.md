# ImportExportObsObjects

Get OBS object list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/connections/{{connection_id}}/obs/objects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --bucket_name
    optional    string    query    Bucket name
  --marker
    optional    string    query    Marker
  --max_keys
    optional    integer    query    Maximum number of returned objects
  --prefix
    optional    string    query    Prefix
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ImportExportObsObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ImportExportObsObjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "bucket_name": "value",
    "marker": "value",
    "max_keys": 1,
    "prefix": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ImportExportObsObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  bucket_name
    string    OBSBucket name
  marker
    string    Specify a marker when listing objects in the bucket as the starting position for listing
  next_marker
    string    If not all results are returned this time, this field will be included in the response request to indicate the last object listed in this request
  truncated
    boolean    Indicates whether all results were returned in this request
  max_keys
    integer    Maximum number of objects to list
  prefix
    string    Specify a prefix when listing objects in the bucket
  common_prefixes.[N]
    array<string>    Group Information
  contents.[N].object_key
    string    Object name
  contents.[N].content_length
    integer    Object file size
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

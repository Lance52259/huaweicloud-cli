# ListLatestVersionFiles

Query the latest versions of all files in a project.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /devreposerver/v5/{{project_id}}/files/version`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**:
    limit.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    optional    string    query    **Definition**:
    Name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Offset
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sort_by
    optional    string    query    **Definition**:
    sort_by.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sort_dir
    optional    string    query    **Definition**:
    sort_dir.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ListLatestVersionFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListLatestVersionFiles --skeleton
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
    "name": "value",
    "offset": 1,
    "sort_by": "value",
    "sort_dir": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ListLatestVersionFiles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N].id
    string    **Definition**
    **id**.
    **Range**
    N/A.
  result.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A.
  result.[N].file_id
    string    **Definition**
    File ID.
    **Range**
    N/A.
  result.[N].name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.[N].path
    string    **Definition**
    File path.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "file_id": "string",
      "id": "string",
      "name": "string",
      "path": "string",
      "project_id": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

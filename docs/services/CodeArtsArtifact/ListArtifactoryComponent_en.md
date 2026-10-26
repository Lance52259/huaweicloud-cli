# ListArtifactoryComponent

Query repository file details

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{repo_name}}/file-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repo_name
    required    string    path    Repository name
  --tenant_id
    required    string    path    Tenant id
  --format
    required    string    query    Repository format
  --path
    required    string    query    Path in the repository
  --instance_id
    optional    string    query    Instance id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ListArtifactoryComponent --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListArtifactoryComponent --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "repo_name": "value",
    "tenant_id": "value"
  },
  "query": {
    "format": "value",
    "instance_id": "value",
    "path": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ListArtifactoryComponent --cli-profile=profileName --cli-jsonInput=request.json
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
  result.repo
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.path
    string    **Definition**
    File path.
    **Range**
    N/A.
  result.name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.created
    string    **Definition**
    Creation time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.createdBy
    string    **Definition**
    Creator.
    **Range**
    N/A.
  result.lastModified
    string    **Definition**
    Last modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.lastUpdated
    string    **Definition**
    Last modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.modifiedBy
    string    **Definition**
    Modifier.
    **Range**
    N/A.
  result.uri
    string    **Definition**
    Access address.
    **Range**
    N/A.
  result.downloadUri
    string    **Definition**
    Download URL.
    **Range**
    N/A.
  result.size
    string    **Definition**
    File size.
    **Range**
    N/A.
  result.attention
    string    **Definition**
    Favorited or not.
    **Range**
    **1**: favorited.
    **0**: not favorited.
  result.checksums.sha512
    string    **Definition**
    SHA-512 checksum.
    **Range**
    N/A.
  result.checksums.sha256
    string    **Definition**
    SHA-256 checksum.
    **Range**
    N/A.
  result.checksums.sha1
    string    **Definition**
    SHA-1 checksum.
    **Range**
    N/A.
  result.checksums.md5
    string    **Definition**
    MD5 checksum.
    **Range**
    N/A.
  result.downloadInfo.uri
    string    **Definition**
    File path.
    **Range**
    N/A.
  result.downloadInfo.downloadCount
    integer    **Definition**
    Download times.
    **Range**
    N/A.
  result.downloadInfo.lastDownloaded
    integer    **Definition**
    Last download time.
    **Range**
    N/A.
  result.downloadInfo.remoteDownloadCount
    integer    **Definition**
    Number of remote downloads.
    **Range**
    N/A.
  result.downloadInfo.remoteLastDownloaded
    integer    **Definition**
    Remote download time.
    **Range**
    N/A.
  result.downloadInfo.lastDownloadedBy
    string    **Definition**
    Last downloaded by.
    **Range**
    N/A.
  result.gavDisplay.gavInfo
    string    **Definition**
    Coordinates.
    **Range**
    N/A.
  result.gavDisplay.configInfo
    string    **Definition**
    Configuration information.
    **Range**
    N/A.
  result.originalChecksums
    object    **Definition**
    Checksums.
    **Range**
    N/A.
  result.displayName
    string    **Definition**
    Display name.
    **Range**
    N/A.
  result.display_size
    string    **Definition**
    Display size.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "string",
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListFiles

Query the file or project list.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `POST /devreposerver/v5/files/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --category
    optional    string    body    **Definition**
    Package status.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --extension
    optional    string    body    **Definition**
    Suffix.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --order_by
    optional    string    body    **Definition**
    Sorting field.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --page_no
    optional    integer    body    **Definition**
    Page number.
    **Constraints**
    N/A.
    **Range**
    Minimum value: **1**
    **Default value**
    **1**
  --page_size
    optional    integer    body    **Definition**
    Page size.
    **Constraints**
    N/A.
    **Range**
    1–100
    **Default value**
    **10**
  --parent_id
    optional    string    body    **Definition**
    Parent directory ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --project_id
    optional    string    body    **Definition**
    Project ID, which uniquely identifies a CodeArts Req project. The value is the same as that of **project_id** in the URL **https://{host}/cloudartifact/project/{project_id}/repository** on the list page of self-hosted repos.
    **Constraints**
    N/A.
    **Range**
    The value can contain up to 32 characters. Only lowercase letters and digits are supported.
    **Default value**
    N/A.
  --search_name
    optional    string    body    **Definition**
    Search keyword.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --search_type
    optional    string    body    **Definition**
    Search type.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --sort
    optional    string    body    **Definition**
    Sorting method.
    **Constraints**
    N/A.
    **Range**
    Ascending or descending.
    **Default value**
    N/A.
  --status
    optional    string    body    **Definition**
    File status.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ListFiles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListFiles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "string",
    "extension": "string",
    "order_by": "string",
    "page_no": 0,
    "page_size": 0,
    "parent_id": "string",
    "project_id": "string",
    "search_name": "string",
    "search_type": "string",
    "sort": "string",
    "status": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ListFiles --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total_records
    integer    **Definition**
    Total number of records.
    **Range**
    N/A.
  result.total_pages
    integer    **Definition**
    Total number of pages.
    **Range**
    N/A.
  result.data.[N].id
    string    **Definition**
    **id**.
    **Range**
    N/A.
  result.data.[N].file_id
    string    **Definition**
    File ID.
    **Range**
    N/A.
  result.data.[N].repo_name
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.data.[N].project_name
    string    **Definition**
    Project name.
    **Range**
    N/A.
  result.data.[N].parent_id
    string    **Definition**
    Parent directory ID.
    **Range**
    N/A.
  result.data.[N].name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.data.[N].file_name
    string    **Definition**
    File name.
    **Range**
    N/A.
  result.data.[N].type
    string    **Definition**
    File type. **folder** indicates a directory, and **file** indicates a file.
    **Range**
    N/A.
  result.data.[N].category
    string    **Definition**
    Release package status. **test** indicates a test package, and **prod** indicates a release package.
    **Range**
    N/A.
  result.data.[N].extension
    string    **Definition**
    File name extension.
    **Range**
    N/A.
  result.data.[N].path
    string    **Definition**
    File path.
    **Range**
    N/A.
  result.data.[N].full_path
    string    **Definition**
    File path (including the project).
    **Range**
    N/A.
  result.data.[N].size
    integer    **Definition**
    File size (in bytes).
    **Range**
    N/A.
  result.data.[N].md5
    string    **Definition**
    MD5.
    **Range**
    N/A.
  result.data.[N].sha256
    string    **Definition**
    SHA-256.
    **Range**
    N/A.
  result.data.[N].download_url
    string    **Definition**
    Download URL.
    **Range**
    N/A.
  result.data.[N].download_url_with_id
    string    **Definition**
    Download URL with an ID.
    **Range**
    N/A.
  result.data.[N].web_url
    string    **Definition**
    **web_url**.
    **Range**
    N/A.
  result.data.[N].version_enable
    boolean    **Definition**
    **version_enable**.
    **Range**
    N/A.
  result.data.[N].migrated_state
    integer    **Definition**
    **migrated_state**.
    **Range**
    N/A.
  result.data.[N].upload_id
    string    **Definition**
    **upload_id**.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "data": [
      {
        "category": "string",
        "download_url": "string",
        "download_url_with_id": "string",
        "extension": "string",
        "file_id": "string",
        "file_name": "string",
        "full_path": "string",
        "id": "string",
        "md5": "string",
        "migrated_state": 0,
        "name": "string",
        "parent_id": "string",
        "path": "string",
        "project_name": "string",
        "repo_name": "string",
        "sha256": "string",
        "size": 0,
        "type": "string",
        "upload_id": "string",
        "version_enable": true,
        "web_url": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

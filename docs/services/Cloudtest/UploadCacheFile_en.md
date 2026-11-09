# UploadCacheFile

Uploading Attachments

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/resources/temp-attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --override
    optional    boolean    query    Whether to overwrite files with the same name
  --parent_type
    optional    string    query    Attachment Mount Resource Type
  --parent_uri
    optional    string    query    Attachment Mount Resource Uri
  --file
    required    file    formData    Content of the uploaded object.。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest UploadCacheFile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest UploadCacheFile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "override": true,
    "parent_type": "value",
    "parent_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest UploadCacheFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.uri
    string    Attachment Uri
  result.value.path
    string    File Path
  result.value.project_id
    string    Project UUID
  result.value.file_path
    string    File Path
  result.value.file_type
    string    File Path
  result.value.doc_name
    string    Document Name
  result.value.store_name
    string    Save File Name
  result.value.doc_id
    integer    Document ID.
  result.value.doc_size
    string    Document Size
  result.value.related_type
    string    Related Type
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    This attribute is available only for internal interfaces.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "doc_id": 0,
      "doc_name": "sourcePaths.txt",
      "doc_size": "11kb",
      "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
      "file_type": "txt",
      "path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
      "project_id": "0000dbab7df44231a72bfa25a1259c73",
      "related_type": "0",
      "store_name": "1626680359242499375.txt",
      "uri": "001rvamqvtp1"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

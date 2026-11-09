# UpdateTestReportCustomDetailByUri

Modifying the Test Report Customization Module

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `PUT /v4/{{project_id}}/versions/{{version_uri}}/test-reports/{{report_uri}}/custom-infos/{{custom_info_uri}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --custom_info_uri
    required    string    path    Test Report Customization Module Uri
  --report_uri
    required    string    path    Test Report Uri
  --version_uri
    required    string    path    Plan URI
  --attachments.[N].doc_id
    optional    string    body    Document ID.
  --attachments.[N].file_name
    optional    string    body    File Name
  --attachments.[N].file_path
    optional    string    body    File Path
  --attachments.[N].file_size
    optional    integer    body    File Size
  --attachments.[N].file_type
    optional    string    body    File Type
  --attachments.[N].related_type
    optional    string    body    Attachment type, 0 Upload other associated documents from the local host.
  --attachments.[N].store_file_name
    optional    string    body    Save File Name
  --description
    optional    string    body    Description
  --name
    optional    string    body    Test Report Custom Module Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest UpdateTestReportCustomDetailByUri --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest UpdateTestReportCustomDetailByUri --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "attachments": [
      {
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "test.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": 592424,
        "file_type": "txt",
        "related_type": "0",
        "store_file_name": "1626680359242499375.txt"
      }
    ],
    "description": "Description",
    "name": "Test Report Custom Module Name"
  },
  "path": {
    "custom_info_uri": "value",
    "project_id": "value",
    "report_uri": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest UpdateTestReportCustomDetailByUri --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value
    string    -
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
    "value": "string"
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

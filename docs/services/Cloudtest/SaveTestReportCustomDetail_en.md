# SaveTestReportCustomDetail

Creating a Test Report Customization Module

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/versions/{{version_uri}}/test-reports/{{report_uri}}/custom-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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

Run `hcloud Cloudtest SaveTestReportCustomDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest SaveTestReportCustomDetail --skeleton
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
    "project_id": "value",
    "report_uri": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest SaveTestReportCustomDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].uri
    string    Test Report Customization Module Uri
  result.value.[N].name
    string    Test Report Custom Module Name
  result.value.[N].display
    integer    Indicates whether to display. The options are as follows( 0, no; 1, yes.)
  result.value.[N].description
    string    Description
  result.value.[N].attachments.[N].uri
    string    Attachment Uri
  result.value.[N].attachments.[N].creator
    string    Creator
  result.value.[N].attachments.[N].updator
    string    Updated by
  result.value.[N].attachments.[N].region
    string    Logical region
  result.value.[N].attachments.[N].doc_id
    string    doc id
  result.value.[N].attachments.[N].parent_uri
    string    Parent node Uri
  result.value.[N].attachments.[N].parent_type
    string    Parent Node Type
  result.value.[N].attachments.[N].file_name
    string    File Name
  result.value.[N].attachments.[N].store_file_name
    string    Save File Name
  result.value.[N].attachments.[N].file_path
    string    File Path
  result.value.[N].attachments.[N].file_size
    integer    File Size
  result.value.[N].attachments.[N].file_type
    string    File Type
  result.value.[N].attachments.[N].system_type
    string    System differentiation：docman or testman
  result.value.[N].attachments.[N].create_time
    string    Creation Time
  result.value.[N].attachments.[N].create_time_timestamp
    integer    Create Timestamp
  result.value.[N].attachments.[N].update_time
    string    Update Time
  result.value.[N].attachments.[N].update_time_timestamp
    integer    Update Timestamp
  result.value.[N].attachments.[N].project_uuid
    string    Project ID
  result.value.[N].attachments.[N].related_type
    string    Attachment type, 0 Upload other associated documents from the local host.
  result.value.[N].creator
    string    Creator ID
  result.value.[N].updator
    string    Modifier ID
  result.value.[N].test_report_uri
    string    Test report URI
  result.value.[N].create_time
    string    Creation time
  result.value.[N].create_timestamp
    integer    Create Timestamp
  result.value.[N].creator_name
    string    Creator Name
  result.value.[N].update_time
    string    Modification Time
  result.value.[N].update_timestamp
    integer    Modify the timestamp.
  result.value.[N].updator_name
    string    Change the name of a person.
  result.reason
    string    Content of the message indicating that the service fails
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
    string    Service address for handling the request.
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
    "value": [
      {
        "attachments": [
          {
            "create_time": "string",
            "create_time_timestamp": 1660617231016,
            "creator": "efdb403066474ab08836b9eeaaa23bca",
            "doc_id": "ab7e0beacc35468da8e265b43404296e",
            "file_name": "newFile1.txt",
            "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
            "file_size": 1111,
            "file_type": "txt",
            "parent_type": "TestCase",
            "parent_uri": "001rvamqvtp1",
            "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
            "region": "cn-north-7",
            "related_type": "0",
            "store_file_name": "1626680359242499375.txt",
            "system_type": "docman",
            "update_time": "string",
            "update_time_timestamp": 1660617231016,
            "updator": "efdb403066474ab08836b9eeaaa23bca",
            "uri": "001rvamqvtp1"
          }
        ],
        "create_time": "string",
        "create_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "Zhang San",
        "description": "Description",
        "display": 0,
        "name": "Test Report Custom Module Name",
        "test_report_uri": "v9040000u5i18kjq",
        "update_time": "string",
        "update_timestamp": 1660617231016,
        "updator": "efdb403066474ab08836b9eeaaa23bca",
        "updator_name": "Zhang San",
        "uri": "v9040000u5i18kjd"
      }
    ]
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

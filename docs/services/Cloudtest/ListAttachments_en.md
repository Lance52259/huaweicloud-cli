# ListAttachments

Querying the Attachment List

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/{{project_id}}/resources/{{resource_uri}}/attachments`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_uri
    required    string    path    Resource uri
  --resource_type
    required    string    query    Resource type
```

## Examples

```bash
hcloud Cloudtest ListAttachments --cli-profile=profileName --project_id=value --resource_uri=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value.[N].uri
    string    Attachment Uri
  result.value.[N].creator
    string    Creator
  result.value.[N].updator
    string    Updated by
  result.value.[N].region
    string    Logical region
  result.value.[N].doc_id
    string    doc id
  result.value.[N].parent_uri
    string    Parent node Uri
  result.value.[N].parent_type
    string    Parent Node Type
  result.value.[N].file_name
    string    File Name
  result.value.[N].store_file_name
    string    Save File Name
  result.value.[N].file_path
    string    File Path
  result.value.[N].file_size
    integer    File Size
  result.value.[N].file_type
    string    File Type
  result.value.[N].system_type
    string    System differentiation：docman or testman
  result.value.[N].create_time
    string    Creation Time
  result.value.[N].create_time_timestamp
    integer    Create Timestamp
  result.value.[N].update_time
    string    Update Time
  result.value.[N].update_time_timestamp
    integer    Update Timestamp
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].related_type
    string    Attachment type, 0 Upload other associated documents from the local host.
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
    "value": [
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

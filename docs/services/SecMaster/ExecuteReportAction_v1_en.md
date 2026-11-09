# ExecuteReportAction

This API is used to manage a security report.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/reports/{{report_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_id
    required    string    path    Report ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --action
    required    string    body    The API action can be **send** or **download**.
  --email_cc
    optional    string    body    CC recipient email address.
  --email_content
    optional    string    body    Email content.
  --email_title
    optional    string    body    Email subject.
  --email_to
    optional    string    body    Recipient email address.
  --page_config.height
    optional    integer    body    Height of the security report.
  --page_config.margin.bottom
    optional    integer    body    Bottom margin of the security report.
  --page_config.margin.left
    optional    integer    body    Left margin of the security report.
  --page_config.margin.right
    optional    integer    body    Right margin of the security report.
  --page_config.margin.top
    optional    integer    body    Top margin of the security report.
  --page_config.width
    optional    integer    body    Width of the security report.
  --report_content
    optional    string    body    Base64 code of the report.
  --report_file_type
    optional    string    body    Attachment type.
  --report_page
    optional    string    body    Base64-encoded content of the security report.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ExecuteReportAction/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ExecuteReportAction/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "download",
    "email_cc": "xx@xxx.com",
    "email_content": "content",
    "email_title": "tittle",
    "email_to": "xx@xxx.com",
    "page_config": {
      "height": 3344,
      "margin": {
        "bottom": 50,
        "left": 50,
        "right": 50,
        "top": 50
      },
      "width": 500
    },
    "report_content": "123",
    "report_file_type": "jpg",
    "report_page": "AAAAA"
  },
  "path": {
    "project_id": "value",
    "report_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ExecuteReportAction/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  file
    object    This API is used to exporting a file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "message": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

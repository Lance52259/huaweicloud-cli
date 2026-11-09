# ConfirmApprovals

Reject/Approve one or more action-id=reject/resolve.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/approvals/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --action-id
    required    string    query    Application processing result type.
    Options:
    - reject: rejected
    - resolve: approved
  --ids.[N]
    required    array<string>    body    Application ID list, which is a string
  --msg
    required    string    body    Approval order information, which is the approval opinion entered by the approver.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ConfirmApprovals --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ConfirmApprovals --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ids": [
      {}
    ],
    "msg": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ConfirmApprovals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    Batch approval ID, which is a string
  data.value.tenant_id
    string    Project ID.
  data.value.group_id
    string    Group ID, which is a string
  data.value.biz_name
    string    Service name.
  data.value.biz_id
    string    Business ID, which is a string
  data.value.operation_status
    string    Operation result type enumeration. RUNNING(Running), SUCCESS(Operation succeeded), and FAILED(Operation failed).
    Options:
    - RUNNING: The task is running.
    - SUCCESS: The operation is successful.
    - FAILED: The operation fails.
  data.value.operation_type
    string    Indicates the type.
  data.value.biz_info
    string    Service details.
  data.value.create_by
    string    Creator.
  data.value.remark
    string    Indicates the remark information.
  data.value.total
    integer    Total number.
  data.value.success
    integer    Number of successful operations.
  data.value.failed
    integer    Indicates the number of failed operations.
  data.value.rate
    string    Indicates the current progress.
  data.value.logs
    string    Logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "biz_id": "string",
      "biz_info": "string",
      "biz_name": "string",
      "create_by": "string",
      "failed": 0,
      "group_id": "string",
      "groups": [
        null
      ],
      "id": "string",
      "logs": "string",
      "operation_status": "RUNNING",
      "operation_type": "string",
      "rate": "string",
      "remark": "string",
      "success": 0,
      "tenant_id": "string",
      "total": 0
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

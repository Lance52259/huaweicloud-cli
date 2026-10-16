# ShowDesignOperationResult

This API is used to obtain the result of a batch operation, for example, converting a logical model to a physical model or reversing a database.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/design/operation-results`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --operation_type
    required    string    query    Batch operation type.
    Enumerated values include:
      - **ER_REVERSE_DB**: reversing a database for relational modeling
      - **TRANSFORM_LOGIC_MODEL**: converting a logical model to a physical model
  --limit
    optional    integer    query    Number of records to be queried on each page, that is, Y records to be queried. The default value is 50, and the value range is [1,100].
  --offset
    optional    integer    query    Start coordinate of the query, that is, the number of skipped data records. The value can only be 0 or an integer multiple of limit. If the value does not meet the requirement, the value is rounded down. The default value is 0.
  --operation_id
    optional    string    query    ID of the batch operation. For converting a logical model to a physical table, set this parameter to the **model_id** of the logical model. For reversing a database, set this parameter to the **model_id** of the target model. The value of **model_id** can be obtained from the API used to [obtain a model](ListWorkspaces.xml).
```

## Examples

1. Run `hcloud DataArtsStudio ShowDesignOperationResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowDesignOperationResult --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "operation_id": "value",
    "operation_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowDesignOperationResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

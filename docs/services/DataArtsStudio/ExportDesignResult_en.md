# ExportDesignResult

Obtain the Excel export result based on the UUID returned when the service data (/export-model) is exported.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/export-result`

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
  --uuid
    required    string    query    UUID returned when the export API is requested.
```

## Examples

```bash
hcloud DataArtsStudio ExportDesignResult --cli-profile=profileName --project_id=value --workspace=value --uuid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.status
    string    Unique value of the export, which is used to query the import result. importing (exporting), fail (export failure), and success (export success).
    Options:
    - importing: The data is being exported.
    - fail: The export fails.
    - success: The export is successful.
  data.group.id
    string    Batch approval ID, which is a string
  data.group.tenant_id
    string    Project ID.
  data.group.group_id
    string    Group ID, which is a string
  data.group.biz_name
    string    Service name.
  data.group.biz_id
    string    Business ID, which is a string
  data.group.operation_status
    string    Operation result type enumeration. RUNNING(Running), SUCCESS(Operation succeeded), and FAILED(Operation failed).
    Options:
    - RUNNING: The task is running.
    - SUCCESS: The operation is successful.
    - FAILED: The operation fails.
  data.group.operation_type
    string    Indicates the type.
  data.group.biz_info
    string    Service details.
  data.group.create_by
    string    Creator.
  data.group.remark
    string    Indicates the remark information.
  data.group.total
    integer    Total number.
  data.group.success
    integer    Number of successful operations.
  data.group.failed
    integer    Indicates the number of failed operations.
  data.group.rate
    string    Indicates the current progress.
  data.group.logs
    string    Logs.
  data.rate
    string    Indicates the current progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "group": null,
    "rate": "0",
    "status": "importing"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {}
}
```
### Error response example (HTTP 401)

```json
{
  "data": {}
}
```
### Error response example (HTTP 403)

```json
{
  "data": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

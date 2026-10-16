# ShowApplyDetail

This API is used to obtain application details.
This function is only used for displaying application details and not for processing. Therefore, background parameters such as the ID are not displayed.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/applys/{{apply_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --apply_id
    required    string    path    Review information ID.
```

## Examples

```bash
hcloud DataArtsStudio ShowApplyDetail --cli-profile=profileName --project_id=value --workspace=value --apply_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID
  api_apply_status
    string    Application status
  api_apply_type
    string    Application type
  api_id
    string    API ID
  api_name
    string    API name
  api_using_time
    integer    Expiry time
  app_id
    string    App ID
  app_name
    string    App name
  apply_time
    integer    Application submission time
  approval_time
    integer    Approval time
  approver_name
    string    Reviewer name
  comment
    string    Review comment
  user_name
    string    Applicant name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "api_apply_status": "STATUS_TYPE_PASSED",
  "api_apply_type": "APPLY_TYPE_APPLY",
  "api_id": null,
  "api_name": "api_demo",
  "api_using_time": 1580452617000,
  "app_id": null,
  "app_name": "app_demo",
  "apply_time": 1578875421000,
  "approval_time": null,
  "approver_name": null,
  "comment": "Passed",
  "id": null,
  "user_name": "Tom"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

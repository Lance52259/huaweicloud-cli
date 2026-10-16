# ShowComponent

This API is used to query plug-in details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/{{component_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --component_id
    required    string    path    Plug-in ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowComponent/v1 --cli-profile=profileName --project_id=value --component_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Response code.
    **Constraints**
    N/A
  message
    string    **Definition**
    Error message in the response.
    **Constraints**
    N/A
  success
    boolean    **Definition**
    Whether the response is successful.
    **Constraints**
    N/A
  request_id
    string    **Definition**
    Request ID.
    **Constraints**
    N/A
  data.id
    string    Plugin ID.
  data.name
    string    Plugin name.
  data.dev_language
    string    Plugin implementation language.
  data.dev_language_version
    string    Plugin implementation language version.
  data.alliance_id
    string    Plugin set ID.
  data.alliance_name
    string    Plugin set name.
  data.description
    string    Plugin description.
  data.logo
    string    Plugin icon.
  data.label
    string    Plugin tag information.
  data.create_time
    string    Creation time.
  data.update_time
    string    Update time.
  data.creator_id
    string    Creator ID.
  data.creator_name
    string    Creator name.
  data.modifier_id
    string    Modifier ID.
  data.modifier_name
    string    Modifier name.
  data.operation_history.[N].operation_name
    string    Operation.
  data.operation_history.[N].operation_time
    string    Time point.
  data.versions.[N].id
    string    Version ID.
  data.versions.[N].version_num
    string    Version number.
  data.versions.[N].version_desc
    string    Version description.
  data.versions.[N].status
    string    Status.
  data.versions.[N].package_name
    string    Package to which the plugin belongs.
  data.versions.[N].component_attachment_id
    string    Attachment ID of the plugin.
  data.versions.[N].sub_version_id
    string    Subscription version ID.
  data.versions.[N].connection_config
    string    Operation connection configuration list.
  data.component_type
    string    Plugin type. **subscribe**: subscribed. **custom**: custom. **system**: built-in.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "alliance_id": "345b3a6c-0d03-40cd-bae4-88b64984743c",
    "alliance_name": "demo_alliance",
    "component_type": "system",
    "create_time": "2024-06-19T19:29:02.000Z+0800",
    "creator_name": "system",
    "description": "demo_description",
    "dev_language": "Python",
    "dev_language_version": "3.7",
    "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48",
    "label": "CLOUD_SERVICE",
    "logo": "demo_log",
    "name": "WAF",
    "operation_history": [
      {
        "operation_name": "Init built-in plug-in",
        "operation_time": "2025-06-30T20:01:33.000Z+0800"
      }
    ],
    "update_time": "2024-06-19T19:29:02.000Z+0800",
    "versions": [
      {
        "component_attachment_id": "730f9679-ba01-4940-8e8d-ae034b5cb6db",
        "connection_config": "[{\"default_value\":\"\",\"description\":\"userName\",\"extra\":\"\",\"key\":\"userName\",\"name\":\"userName\",\"readonly\":false,\"required\":false,\"type\":\"String\",\"value\":null}]",
        "id": "181ea750-645c-4515-b78f-76162dab9976",
        "package_name": "com.soar.ext.app.httpplugin",
        "status": "publish",
        "sub_version_id": "181ea750-645c-4515-b78f-76162dab9976",
        "version_desc": "0.0.1",
        "version_num": "0.0.1"
      }
    ]
  },
  "message": "message",
  "request_id": "xxxxxx",
  "success": true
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

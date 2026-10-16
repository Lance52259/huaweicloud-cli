# ListComponents

This API is used to query the plug-in definition list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ListComponents/v1 --cli-profile=profileName --project_id=value --workspace_id=value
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
  total
    integer    **Definition**
    Total data records.
    **Constraints**
    N/A
  size
    integer    **Definition**
    Current page size.
    **Constraints**
    N/A
  page
    integer    **Definition**
    Current page number.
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
  data.[N].id
    string    Plugin ID.
  data.[N].name
    string    Plugin name.
  data.[N].dev_language
    string    Plugin implementation language.
  data.[N].dev_language_version
    string    Plugin implementation language version.
  data.[N].alliance_id
    string    Plugin set ID.
  data.[N].alliance_name
    string    Plugin set name.
  data.[N].description
    string    Plugin description.
  data.[N].logo
    string    Plugin icon.
  data.[N].label
    string    Plugin tag information.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
  data.[N].creator_id
    string    Creator ID.
  data.[N].creator_name
    string    Creator name.
  data.[N].modifier_id
    string    Modifier ID.
  data.[N].modifier_name
    string    Modifier name.
  data.[N].operation_history.[N].operation_name
    string    Operation.
  data.[N].operation_history.[N].operation_time
    string    Time point.
  data.[N].versions.[N].id
    string    Version ID.
  data.[N].versions.[N].version_num
    string    Version number.
  data.[N].versions.[N].version_desc
    string    Version description.
  data.[N].versions.[N].status
    string    Status.
  data.[N].versions.[N].package_name
    string    Package to which the plugin belongs.
  data.[N].versions.[N].component_attachment_id
    string    Attachment ID of the plugin.
  data.[N].versions.[N].sub_version_id
    string    Subscription version ID.
  data.[N].versions.[N].connection_config
    string    Operation connection configuration list.
  data.[N].component_type
    string    Plugin type. **subscribe**: subscribed. **custom**: custom. **system**: built-in.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "alliance_id": "345b3a6c-0d03-40cd-bae4-88b64984743c",
      "alliance_name": "demo_alliance",
      "component_type": "system",
      "create_time": "2024-06-19T19:29:02.000Z+0800",
      "creator_id": "system",
      "creator_name": "system",
      "description": "demo_description",
      "dev_language": "Python",
      "dev_language_version": "3.7",
      "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48",
      "label": "CLOUD_SERVICE",
      "logo": "demo_log",
      "modifier_id": "system",
      "modifier_name": "system",
      "name": "WAF",
      "operation_history": [],
      "update_time": "2024-06-19T19:29:02.000Z+0800",
      "versions": [
        {
          "id": "cf4caa8c-f390-4b9e-a911-f5fc27277705",
          "status": "publish",
          "sub_version_id": "cf4caa8c-f390-4b9e-a911-f5fc27277705",
          "version_num": "0.0.1"
        }
      ]
    }
  ],
  "message": "message",
  "page": 1,
  "request_id": "",
  "size": 10,
  "success": true,
  "total": 1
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

# ShowGroupSettingsInheritCfg

This API is used to obtain the inheritance configuration items of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/settings-inherit-cfg`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowGroupSettingsInheritCfg/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "can_update": null,
  "change_requests": 0,
  "committer_settings": 0,
  "cr_comment_templates": 0,
  "cr_evaluation": 0,
  "created_at": "2025-05-22 22:43:07 +0800",
  "custom_ctrl_items": 0,
  "deploy_keys": 1000,
  "e2e_settings": 1000,
  "id": 352996,
  "issue_templates": 0,
  "issues": 0,
  "merge_requests": 1000,
  "mr_branch_policies": 1000,
  "namespace_id": 2111918419,
  "ownership": 0,
  "parent_id": 0,
  "pbi": 0,
  "pipeline_settings": 0,
  "product_id": null,
  "protected_branches": 1000,
  "protected_tags": 1003,
  "push_rules": 1000,
  "repository_settings": 1000,
  "reviews": 0,
  "stream_event_settings": 0,
  "update_at": "2025-05-22 22:43:07 +0800",
  "watermark": 1000,
  "webhook_settings": 1000
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.004404",
  "error_msg": "Group Not Found. Group Not Found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowGroupsInherit

This API is used to obtain the inheritance settings of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/inherit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --setting_type
    required    string    query    **Definition**:
    Mandatory. Setting types. protected_branches: protected branches; protected_tags: protected tags; push_rules: push rules; merge_requests: merge request; mr_branch_policies: merged branches; reviews: review comments; e2e_settings: e2e settings; webhook_settings: hook settings; deploy_keys: deploy keys; watermark: watermark; repository_settings: repository settings.
```

## Examples

```bash
hcloud CodeArtsRepo ShowGroupsInherit/v4 --cli-profile=profileName --group_id=1 --setting_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  group_id
    string    **Definition:**
    Repository group ID.
    **Value range:**
    1 to 1,000 characters.
  source_setting
    string    **Definition:**
    Resource type settings.
    **Value range:**
    1 to 1,000 characters.
  project_id
    string    **Definition:**
    Project ID.
    **Value range:**
    1 to 1,000 characters.
  upward_inherit_editable
    boolean    **Definition:**
    Whether the current setting items can be edited during upward inheritance.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "group_id": 2111919928,
  "project_id": "c65b44ca43b04961860e728cb91acfc6",
  "source_setting": "group",
  "upward_inherit_editable": true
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

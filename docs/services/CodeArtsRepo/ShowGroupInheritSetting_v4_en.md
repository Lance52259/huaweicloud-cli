# ShowGroupInheritSetting

This API is used to obtain the inheritance configuration items of a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/inherit-setting`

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
```

## Examples

```bash
hcloud CodeArtsRepo ShowGroupInheritSetting/v4 --cli-profile=profileName --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].name
    string    **Definition**:
    Source type
    **Constraints**:
    N/A
    **Value range**:
    - protected_branches: Protected branch settings
    - protected_tags: Protected tag settings
    - repository_settings: Repository settings
    - push_rules: Commit rule settings
    - merge_requests: Merge request settings
    - e2e_settings: E2E settings
    - watermark: Watermark settings
    - webhook_settings: Webhook settings
    - mr_branch_policies: Merge branch policy settings
    - reviews: review settings
    - deploy_keys: deployment parameter settings
    **Default value**:
    N/A
  [N].inherit_mod
    string    **Definition**:
    Inheritance settings
    **Constraints**:
    N/A
    **Value range**:
    - force_inherit: force inherit configuration
    - custom: use current configuration
    **Default value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "inherit_mod": "custom",
    "name": "protected_branches"
  },
  {
    "inherit_mod": "custom",
    "name": "protected_tags"
  },
  {
    "inherit_mod": "inherit",
    "name": "repository_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "push_rules"
  },
  {
    "inherit_mod": "inherit",
    "name": "merge_requests"
  },
  {
    "inherit_mod": "inherit",
    "name": "e2e_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "watermark"
  },
  {
    "inherit_mod": "inherit",
    "name": "webhook_settings"
  },
  {
    "inherit_mod": "inherit",
    "name": "mr_branch_policies"
  },
  {
    "inherit_mod": "inherit",
    "name": "reviews"
  },
  {
    "inherit_mod": "inherit",
    "name": "deploy_keys"
  }
]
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

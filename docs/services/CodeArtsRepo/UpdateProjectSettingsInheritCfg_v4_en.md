# UpdateProjectSettingsInheritCfg

This API is used to update inherited project settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/settings-inherit-cfg`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --data.[N].inherit_mod
    optional    string    body    **Definition**:
    Inheritance settings
    **Constraints**:
    N/A
    **Value range**:
    - force_inherit: force inherit configuration
    - custom: use current configuration
    **Default value**:
    N/A
  --data.[N].name
    optional    string    body    **Definition**:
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
```

## Examples

```bash
hcloud CodeArtsRepo UpdateProjectSettingsInheritCfg/v4 --cli-profile=profileName --project_id=value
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
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

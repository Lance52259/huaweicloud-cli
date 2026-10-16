# UpdateRepositoryInheritSetting

This API is used to modify repository inheritance settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/inherit-setting`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --data.[N].inherit_mod
    optional    string    body    **Definition:**
    Inheritance settings.
    **Constraints:**
    N/A.
    **Value range:**
    - **inherit**: Inherit the upper-level configuration.
    - **custom**: Use the current repository configuration.
    **Default value:**
    N/A.
  --data.[N].name
    optional    string    body    **Definition**
    Source type.
    **Constraints**
    N/A
    **Range**
    - **protected_branches**: Protected branch settings.
    - **protected_tags**: Protected tag settings.
    - **repository_settings**: Repository settings.
    - **push_rules**: Commit rule settings.
    - **merge_requests**: Merge request settings.
    - **mr_branch_policies**: Branch policy settings.
    - **reviews**: Review comment settings.
    - **e2e_settings**: E2E settings.
    - **watermark**: Watermark settings.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo UpdateRepositoryInheritSetting/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "inherit_mod": "inherit",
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
    "name": "mr_branch_policies"
  },
  {
    "inherit_mod": "inherit",
    "name": "reviews"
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

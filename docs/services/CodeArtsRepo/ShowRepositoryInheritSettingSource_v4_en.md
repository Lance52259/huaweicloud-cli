# ShowRepositoryInheritSettingSource

This API is used to view the source of repository inheritance settings.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/inherit-setting-source`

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
  --name
    required    string    query    **Definition**
    Set the name.
    **Constraints**
    N/A
    **Range**
    - **protected_branches**: Protected branch.
    - **protected_tags**: Protected tag.
    - **merge_requests**: Merge request.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryInheritSettingSource/v4 --cli-profile=profileName --repository_id=1 --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "source_id": "2112024386",
  "source_type": "repository",
  "upward_inherit_editable": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

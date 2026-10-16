# ListChildProxyRepositoriesList

Obtain proxy repositories in a virtual repository.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/repositories/proxy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repo_id
    required    string    query    **Definition**:
    Repository ID. The format is *{region}*_*{domainId}*_*{format}*_*{sequence}*. You can find the repository ID on the general page of your self-hosted repos. It is the string located between the last two slashes (/) in the repository URL.
    **Constraints**:
    N/A
    **Value range**:
    The **region** and **domainId** in the repository ID must be valid values. The valid values of **format** are **npm**, **go**, **pypi**, **rpm**, **composer**, **maven**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, and **ohpm**. The upper limit of **sequence** varies depending on the package.
    **Default value**:
    N/A
  --type
    optional    string    query    **Definition**:
    **type**.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsArtifact ListChildProxyRepositoriesList --cli-profile=profileName --repo_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N]
    array<string>    **Definition**
    Repository list.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "created_time": "string",
      "created_user_id": "string",
      "created_user_name": "string",
      "default_deploy_repository": "string",
      "deployment_policy": "string",
      "description": "string",
      "disable": true,
      "display_name": "string",
      "domain_id": "string",
      "excludes_pattern": "string",
      "format": "string",
      "includes_pattern": "**/*",
      "migrate_flag": 0,
      "modified_time": "string",
      "modified_user_id": "string",
      "modified_user_name": "string",
      "name": "string",
      "nexu_repo": true,
      "npm": "string",
      "package_type": "string",
      "parent_repo_name": "string",
      "password": "string",
      "policy": "string",
      "project_id": "string",
      "proxy": "string",
      "pypi_registry_url": "string",
      "region": "string",
      "release": "string",
      "release_status": "string",
      "remote_auth": "string",
      "remote_url": "string",
      "repositories": "string",
      "repository_ids": "string",
      "repository_name": "string",
      "scope": 0,
      "share_right": "string",
      "snapshot": "string",
      "snapshot_status": "string",
      "status": "string",
      "tab_id": "string",
      "type": "string",
      "uri": "string",
      "url": "string",
      "user_name": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListMavenList

Query Maven repositories.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/maven/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --access
    optional    string    query    **Definition**:
    Permission filtering setting, which allows read (r) and read-write (rw) permissions.
    **Constraints**:
    N/A
    **Value range**:
    **r** and **rw**.
    **Default value**:
    **r**.
  --default
    optional    boolean    query    **Definition**:
    Whether to return the default repository.
    **Constraints**:
    N/A
    **Value range**:
    **true** and **false**.
    **Default value**:
    **false**
  --policy
    optional    string    query    **Definition**:
    Repository type. The options are **snapshot** or **release**.
    **Constraints**:
    N/A
    **Value range**:
    **snapshot** and **release**
    **Default value**:
    N/A
  --project_id
    optional    string    query    **Definition**:
    Project ID. It can be obtained by calling an API or from the console. For details about how to obtain the project ID, see *Obtaining a Project ID (CloudArtifact_api_0015.xml)*.
    **Constraints**:
    The value can contain 32 characters. Only letters and digits are supported.
    **Value range**:
    N/A
    **Default value**:
    None
  --repo_ids
    optional    string    query    **Definition**:
    Repository IDs. Use commas (,) to separate multiple repository IDs. The repository ID is in the format of *{region}*_*{domainId}*_*{format}*_*{sequence}*. You can find the repository ID on the general page of your self-hosted repos. It is the string located between the last two slashes (/) in the repository URL.
    **Constraints**:
    N/A
    **Value range**:
    Maximum length: 512 characters.
    **Default value**:
    N/A
```

## Examples

1. Run `hcloud CodeArtsArtifact ListMavenList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListMavenList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "access": "value",
    "default": true,
    "policy": "value",
    "project_id": "value",
    "repo_ids": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListMavenList --cli-profile=profileName --cli-jsonInput=request.json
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

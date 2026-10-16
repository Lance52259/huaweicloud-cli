# ShowRepositoryRolesPrivilege

Query repository permissions.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/repositories/{{project_id}}/{{repo_id}}/privileges`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --x-language
    optional    string    header    **Definition**:
    Language type.
    **Constraints**:
    N/A
    **Value range**:
    **zh-cn** and **en-us**.
    **Default value**:
    **zh-cn**.
  --repo_id
    required    string    path    **Definition**:
    Repository ID. You can view the repository ID on the **General** page of the repository.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    None
```

## Examples

```bash
hcloud CodeArtsArtifact ShowRepositoryRolesPrivilege --cli-profile=profileName --project_id=value --repo_id=value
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
  result.$role_name.[N].role_id
    string    **Definition**
    Role ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].role_name
    string    **Definition**
    Role name.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].role_chinese_name
    string    **Definition**
    Role name (CN).
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].project_id
    string    **Definition**
    Project ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].area_service_id
    string    **Definition**
    Region service ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].granted_object_path
    string    **Definition**
    Authorization object path.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].granted_object_type_id
    string    **Definition**
    Authorization object ID.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].operations
    string    **Definition**
    Operation permission. Use commas (,) to separate multiple permissions.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  result.$role_name.[N].operations_index.[N]
    array<integer>    **Definition**
    Operation permission index.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "string",
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

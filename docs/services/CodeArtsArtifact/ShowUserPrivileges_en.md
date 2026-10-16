# ShowUserPrivileges

This API is used to query permissions of a user for a project.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v3/user/{{project_id}}/privileges`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CodeArtsArtifact ShowUserPrivileges --cli-profile=profileName --project_id=value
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
  traceId
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.operations
    string    **Definition**
    Operation list.
    **Range**
    Strings separated by commas (,).
  result.operationsIndex.[N]
    array<integer>    **Definition**
    Operation sequence number.
    **Range**
    Number.
  result.role_id
    string    **Definition**
    Role ID.
    **Range**
    Max. 32 characters, including letters and digits.
  result.role_name
    string    **Definition**
    Role name (EN).
    **Range**
    **Project manager**, **Product manager**, **Test manager**, **Operation manager**, **System engineer**, **Committer**, **Developer**, **Tester**, **Participant**, **Viewer**, and custom roles.
  result.role_chinese_name
    string    **Definition**
    Role name (CN)
    **Range**
    **Project manager**, **Product manager**, **Test manager**, **Operation manager**, **System engineer**, **Committer**, **Developer**, **Tester**, **Participant**, **Viewer**, and custom roles.
  result.project_id
    string    Project ID.
    **Range**
    Max. 32 characters, including letters and digits.
  result.area_service_id
    string    **Definition**
    Area service ID.
    **Range**
    Max. 32 characters, including letters and digits.
  result.granted_object_path
    string    **Definition**
    Authorization object path.
    **Range**
    The value can contain letters, digits, slashes (/), and asterisks (*).
  result.granted_object_type_id
    string    **Definition**
    Authorization object type ID.
    **Range**
    Max. 32 characters, including letters and digits.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "area_service_id": "string",
    "granted_object_path": "string",
    "granted_object_type_id": "string",
    "operations": "string",
    "operationsIndex": [
      0
    ],
    "project_id": "string",
    "role_chinese_name": "string",
    "role_id": "string",
    "role_name": "string"
  },
  "status": "string",
  "traceId": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowProjectVersionsCount

When there are many versions in release repos, you can query the number of versions in release repos by project ID to manage and track the release of different versions. You can also use this API to filter versions by version name.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /v5/{{project_id}}/versions/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --build_version
    optional    string    query    **Definition**
    Name of the release repo version.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are supported.
    **Default value**
    N/A
```

## Examples

```bash
hcloud CodeArtsArtifact ShowProjectVersionsCount --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the query for the number of versions in a project.
    **Range**
    - **success**: The number of versions in the project is queried successfully.
    - **error**: Failed to query the number of versions in the project.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.count
    integer    **Definition**
    Number of versions in a project.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "count": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

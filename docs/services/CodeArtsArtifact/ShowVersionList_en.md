# ShowVersionList

When there are many release repo versions, you can query the versions of the release repo by project ID on different pages. This API is used for fuzzy search by version name.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /v5/{{project_id}}/versions`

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
  --limit
    optional    integer    query    **Definition**
    Number of records on each page in a pagination query.
    **Constraints**
    N/A
    **Range**
    1–100
    **Default value**
    **10**
  --offset
    optional    integer    query    **Definition**
    Start position for pagination query.
    **Constraints**
    N/A
    **Range**
    0–10,000,000
    **Default value**
    **0**
```

## Examples

```bash
hcloud CodeArtsArtifact ShowVersionList --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the query for the release repo version list.
    **Range**
    - **success**: The release repo version list is queried successfully.
    - **error**: Failed to query the release repo version list.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N].category
    string    **Definition**
    Status of the release repo version.
    **Range**
    - **test**: test package
    - **prod**: release package
  result.[N].build_version
    string    **Definition**
    Name of the release repo version.
    **Range**
    N/A
  result.[N].files_count
    integer    **Definition**
    Number of files in a version.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "build_version": "string",
      "category": "string",
      "files_count": 0
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListProjectUsers

Query users in a project.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/projects/{{project_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --repo_id
    required    string    query    **Definition**:
    Repository ID. You can view the repository ID on the **General** page of the repository.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    None
  --page_no
    optional    integer    query    **Definition**:
    Number of pages in a pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–2,147,483,647
    **Default value**:
    1
  --page_size
    optional    integer    query    **Definition**:
    Number of records on each page during the pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–100
    **Default value**:
    **10**
  --scene
    optional    string    query    **Definition**:
    **scene**.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    None
```

## Examples

1. Run `hcloud CodeArtsArtifact ListProjectUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ListProjectUsers --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "page_no": 1,
    "page_size": 1,
    "repo_id": "value",
    "scene": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListProjectUsers --cli-profile=profileName --cli-jsonInput=request.json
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
  result.total
    integer    **Definition**
    Number of users.
    **Range**
    N/A.
  result.list.[N].user_id
    string    **Definition**
    User ID.
    **Range**
    N/A.
  result.list.[N].domain_id
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.list.[N].user_name
    string    **Definition**
    Username.
    **Range**
    N/A.
  result.list.[N].repo_id
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.list.[N].privilege
    string    **Definition**
    Permission information.
    **Range**
    N/A.
  result.list.[N].role_id
    string    **Definition**
    Role ID.
    **Range**
    N/A.
  result.list.[N].role_name
    string    **Definition**
    Role name.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "list": [
      {
        "domain_id": "string",
        "privilege": "string",
        "repo_id": "string",
        "role_id": "string",
        "role_name": "string",
        "user_id": "string",
        "user_name": "string"
      }
    ],
    "total": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

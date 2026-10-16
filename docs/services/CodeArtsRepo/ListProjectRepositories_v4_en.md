# ListProjectRepositories

This API is used to obtain the repository list of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition**:
    Sorting field
    **Value range**:
    - id: repository ID
    - name: repository name
    - created_at: creation time
    - updated_at: update time
    **Constraints**:
    N/A
    **Default value**:
    updated_at
  --search
    optional    string    query    **Definition**:
    Keyword for searching for a repository
    **Value range**:
    N/A
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --sort
    optional    string    query    **Definition**:
    Sorting field
    **Value range**:
    - asc: ascending order
    - desc: descending order
    **Constraints**:
    N/A
    **Default value**:
    desc
```

## Examples

1. Run `hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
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
    "archived": false,
    "develop_mode": "normal",
    "id": 2112041493,
    "name": "test3",
    "name_with_namespace": "3e1f6634946144c2b1ccb46fb8152b8f / test3",
    "namespace": "3e1f6634946144c2b1ccb46fb8152b8f/test3",
    "path": "test3",
    "security": "internal",
    "status": "0",
    "visibility": "private"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

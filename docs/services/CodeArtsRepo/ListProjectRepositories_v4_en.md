# ListProjectRepositories

This API is used to obtain the repository list of a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListProjectRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition**:
    Repository ID
    **Constraints**:
    N/A
  [N].name
    string    **Definition**:
    Repository name
    **Constraints**:
    N/A
  [N].namespace
    string    **Definition**:
    Namespace
    **Constraints**:
    N/A
  [N].path
    string    **Definition**:
    Repository path
    **Constraints**:
    N/A
  [N].develop_mode
    string    **Definition**:
    Development mode
    Enumerated values. normal: merge request mode; CR: change request mode
    **Constraints**:
    N/A
  [N].visibility
    string    **Definition**:
    Repository visibility
    Enumerated values. private: internal; public: public
    **Constraints**:
    N/A
  [N].security
    string    **Definition**:
    Security level
    Enumerated values. product_internal: public within the project; tenant_internal: public within tenant
    **Constraints**:
    N/A
  [N].name_with_namespace
    string    **Definition**:
    Repository name with a namespace
    **Constraints**:
    N/A
  [N].archived
    boolean    **Definition**:
    Archived or not. true: archived; false: not archived
    **Constraints**:
    N/A
  [N].status
    string    **Definition**:
    Repository status
    **Constraints**:
    N/A
```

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

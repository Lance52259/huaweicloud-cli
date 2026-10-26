# ListProjectSubgroupsAndRepositories

This API is used to obtain the list of repository groups and repositories in a project.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/subgroups-and-repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --archived
    optional    boolean    query    **Definition**
    Archived or not.
  --filter
    optional    integer    query    **Definition**
    Search criteria, name.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition**
    Sorting order. id: unique identifier. name: name. created_at: creation time. updated_at: update time.
  --sort
    optional    string    query    **Definition**
    Sorting order. asc: ascending. desc: descending
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "archived": true,
    "filter": 1,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListProjectSubgroupsAndRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-06-03T22:45:31+08:00",
    "descendant_type": "Group",
    "description": null,
    "develop_mode": "normal",
    "full_name": "p_group3",
    "full_path": "p_group3",
    "group_level": 1,
    "group_members_count": 2,
    "group_role": 50,
    "id": 2111919928,
    "is_group_creator": 1,
    "is_project_admin": 1,
    "is_repo_creator": 0,
    "name": "p_group3",
    "path": "p_group3",
    "project_count": 0,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "project_name": "Null: Project name",
    "role_namecn": "Project administrator",
    "role_nameen": "project_admin",
    "role_show_flag": 6,
    "star_time": 1749955042000,
    "starred": false,
    "subgroup_count": 1,
    "updated_at_timestamp": 1748904331000,
    "visibility": "private",
    "visibility_level": 0
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.004403",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

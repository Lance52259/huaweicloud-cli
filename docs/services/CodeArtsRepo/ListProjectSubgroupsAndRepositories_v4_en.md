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

Successful response (HTTP 200) fields:

```text
  [N].project_id
    string    **Definition:**
    Project ID.
    **Value range:**
    1 to 1,000 characters.
  [N].project_name
    string    **Definition:**
    Project name.
    **Value range:**
    1 to 1,000 characters.
  [N].role_namecn
    string    **Definition:**
    Role name in Chinese.
    **Value range:**
    1 to 1,000 characters.
  [N].role_nameen
    string    **Definition:**
    Role name in English.
    **Value range:**
    1 to 1,000 characters.
  [N].full_name
    string    **Definition:**
    Full name.
    **Value range:**
    1 to 1,000 characters.
  [N].full_path
    string    **Definition:**
    Full path.
    **Value range:**
    1 to 1,000 characters.
  [N].created_at
    string    **Definition:**
    Creation time.
    **Value range:**
    1 to 1,000 characters.
  [N].updated_at_timestamp
    integer    **Definition:**
    Update timestamp.
    **Value range:**
    1 to 1,000 characters.
  [N].star_time
    integer    **Definition:**
    Start timestamp.
    **Value range:**
    1 to 1,000 characters.
  [N].starred
    boolean    **Definition:**
    Whether to add it to favorites.
  [N].develop_mode
    string    **Definition:**
    Development mode. Normal: CR.
    **Value range:**
    1 to 1,000 characters.
  [N].id
    integer    **Definition:**
    Repository or repository group ID.
  [N].name
    string    **Definition:**
    Repository group or repository name.
    **Value range:**
    1 to 1,000 characters.
  [N].path
    string    **Definition:**
    Path.
    **Value range:**
    1 to 1,000 characters.
  [N].group_level
    integer    **Definition:**
    Repository group level.
  [N].description
    string    **Definition:**
    Description of the repository group or repository.
    **Value range:**
    1 to 1,000 characters.
  [N].subgroup_count
    integer    **Definition:**
    Number of child repository groups.
  [N].project_count
    integer    **Definition:**
    Number of repositories.
  [N].group_role
    integer    **Definition:**
    Repository group role.
  [N].group_members_count
    integer    **Definition:**
    Number of members in a repository group.
  [N].descendant_type
    string    **Definition:**
    Resource type: group or project.
    **Value range:**
    1 to 1,000 characters.
  [N].visibility_level
    integer    **Definition:**
    Visibility level: **0** (private) or **20** (public).
  [N].visibility
    string    **Definition:**
    Visibility: private or public.
    **Value range:**
    1 to 1,000 characters.
  [N].is_project_admin
    integer    **Definition:**
    Whether the current user is the project creator.
  [N].is_group_creator
    integer    **Definition:**
    Whether the current user is the creator of a repository group.
  [N].is_repo_creator
    integer    **Definition:**
    Whether the current user is the repository creator.
  [N].role_show_flag
    integer    **Definition:**
    Role display flag.
  [N].uuid
    string    **Definition:**
    Repository UUID.
    **Value range:**
    1 to 1,000 characters.
  [N].forks_count
    integer    **Definition:**
    Number of forks.
  [N].is_kia
    boolean    **Definition:**
    Whether it is Kia.
  [N].is_owner
    boolean    **Definition:**
    Owner or not.
  [N].archived
    boolean    **Definition:**
    Whether it is archived.
  [N].last_repository_updated_at
    string    **Definition:**
    Last update time of the repository.
    **Value range:**
    1 to 1,000 characters.
  [N].open_merge_requests_count
    integer    **Definition:**
    Number of enabled MRs.
  [N].all_merge_requests_count
    integer    **Definition:**
    Total number of MRs.
  [N].project_role
    integer    **Definition:**
    Repository role.
  [N].project_members_count
    integer    **Definition:**
    Number of forks.
  [N].project_creator.id
    integer    **Definition:**
    Unique ID.
  [N].project_creator.name
    string    **Definition:**
    Name.
    **Value range:**
    1 to 1,000 characters.
  [N].project_creator.username
    string    **Definition:**
    iam_id.
    **Value range:**
    1 to 1,000 characters.
  [N].star_count
    integer    **Definition:**
    Number of forks.
  [N].tag_list.[N]
    array<string>    **Definition:**
    Tag list.
  [N].http_url_to_repo
    string    **Definition:**
    HTTP URL of the repository.
    **Value range:**
    1 to 1,000 characters.
  [N].ssh_url_to_repo
    string    **Definition:**
    SSH URL of the repository.
    **Value range:**
    1 to 1,000 characters.
  [N].status
    integer    **Definition:**
    Status.
  [N].active_statistic.[N]
    array<integer>    **Definition:**
    Active user statistics.
  [N].security_tag
    string    **Definition:**
    Security tag.
    **Value range:**
    1 to 1,000 characters.
```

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

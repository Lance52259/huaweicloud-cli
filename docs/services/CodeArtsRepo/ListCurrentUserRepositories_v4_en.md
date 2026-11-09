# ListCurrentUserRepositories

This API is used to obtain the repository of the current login user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --archived
    optional    boolean    query    **Definition**:
    Archived or not.
    **Value range**:
    - true: yes
    - false: no
    **Constraints**:
    N/A
    **Default value**:
    false.
  --include_abnormal
    optional    boolean    query    **Definition**:
    Whether to include repositories in abnormal states.
    **Value range**:
    - true: yes
    - false: no
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --membership
    optional    boolean    query    **Definition**:
    Repositories that you participate in (as repository member)
    **Value range**:
    - true: joined repositories
    - false: no filtering
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition**:
    Sorting field
    **Value range**:
    - created_at: creation time
    - updated_at: update time
    **Constraints**:
    N/A
    **Default value**:
    created_at
  --search
    optional    string    query    **Definition**:
    Repository search
    **Value range**:
    1–512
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
  --starred
    optional    boolean    query    **Definition**:
    Favorited repository
    **Value range**:
    - true: favorited
    - false: not favorited
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --user_created
    optional    boolean    query    **Definition**:
    Created repository
    **Value range**:
    - true: Filter the repositories created by the current user.
    - false: no filtering
    **Constraints**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "archived": true,
    "include_abnormal": true,
    "limit": 1,
    "membership": true,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "starred": true,
    "user_created": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListCurrentUserRepositories/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Repository ID.
    **Constraints:**
    N/A.
  [N].name
    string    **Definition:**
    Repository name.
    **Constraints:**
    N/A.
  [N].namespace
    string    **Definition:**
    Namespace.
    **Constraints:**
    N/A.
  [N].path
    string    **Definition:**
    Repository path.
    **Constraints:**
    N/A.
  [N].develop_mode
    string    **Definition:**
    Development mode.
    **Constraints:**
    N/A.
  [N].visibility
    string    **Definition:**
    Visibility.
    **Constraints:**
    N/A.
  [N].security
    string    **Definition:**
    Security level.
    **Constraints:**
    N/A.
  [N].star_count
    integer    **Definition:**
    Follows.
    **Constraints:**
    N/A.
  [N].forks_count
    integer    **Definition:**
    Number of forks.
    **Constraints:**
    N/A.
  [N].open_issues_count
    integer    **Definition:**
    Number of enabled issues.
    **Constraints:**
    N/A.
  [N].open_merge_requests_count
    integer    **Definition:**
    Number of enabled merge requests.
    **Constraints:**
    N/A.
  [N].starred
    boolean    **Definition:**
    Favorite or not.
    **Constraints:**
    N/A.
  [N].name_with_namespace
    string    **Definition:**
    Repository name with a namespace.
    **Constraints:**
    N/A.
  [N].last_activity_at
    string    **Definition:**
    Time when the last action was performed.
    **Constraints:**
    N/A.
  [N].forked_from_repository.name_with_namespace
    string    **Definition:**
    Name of a repository that has a namespace.
    **Constraints:**
    N/A.
  [N].forked_from_repository.path_with_namespace
    string    **Definition:**
    Repository path that has a namespace.
    **Constraints:**
    N/A.
  [N].forked_from_repository.name
    string    **Definition:**
    Repository name.
    **Constraints:**
    N/A.
  [N].forked_from_repository.namespace
    string    **Definition:**
    Namespace.
    **Constraints:**
    N/A.
  [N].forked_from_repository.id
    integer    **Definition:**
    Repository ID.
    **Constraints:**
    N/A.
  [N].forked_from_repository.project_id
    string    **Definition:**
    Product ID.
    **Constraints:**
    N/A.
  [N].forked_from_repository.project_name
    string    **Definition:**
    Product name.
    **Constraints:**
    N/A.
  [N].permissions
    integer    **Definition:**
    Permission.
    **Constraints:**
    N/A.
  [N].archived
    boolean    **Definition:**
    Archived or not.
    **Constraints:**
    N/A.
  [N].member_count
    integer    **Definition:**
    Number of members.
    **Constraints:**
    N/A.
  [N].uuid
    string    **Definition:**
    Unique repository identifier.
    **Constraints:**
    N/A.
  [N].description
    string    **Definition:**
    Repository description.
    **Constraints:**
    N/A.
  [N].last_repository_updated_at
    string    **Definition:**
    Last update time.
    **Constraints:**
    N/A.
  [N].ssh_url_to_repo
    string    **Definition:**
    SSH repository URL.
    **Constraints:**
    N/A.
  [N].http_url_to_repo
    string    **Definition:**
    HTTP repository URL.
    **Constraints:**
    N/A.
  [N].status
    string    **Definition:**
    Repository status.
    **Constraints:**
    N/A.
  [N].active_statistic.[N]
    array<integer>    **Definition:**
    Active user statistics.
    **Constraints:**
    N/A.
  [N].project_name
    string    **Definition:**
    Project name.
    **Constraints:**
    N/A.
  [N].project_id
    string    **Definition:**
    Project ID.
    **Constraints:**
    N/A.
  [N].project_is_delete
    boolean    **Definition:**
    Whether to delete the project.
    **Constraints:**
    N/A.
  [N].creator_id
    integer    **Definition:**
    Creator ID.
    **Constraints:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "active_statistic": [
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      2,
      0
    ],
    "archived": false,
    "creator_id": 1,
    "description": "",
    "develop_mode": "normal",
    "forked_from_repository": {},
    "forks_count": 0,
    "http_url_to_repo": "https://repo.com/80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01.git",
    "id": 2112036156,
    "last_activity_at": "2025-06-19T19:30:41+08:00",
    "last_repository_updated_at": "2025-06-19T19:30:41+08:00",
    "member_count": 4,
    "name": "GPublic01",
    "name_with_namespace": "80ffa3ec7a6d4ba9ba33aaddce828d26 / G001 / GPublic01",
    "namespace": "80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01",
    "open_merge_requests_count": 0,
    "path": "GPublic01",
    "permissions": 50,
    "project_id": "80ffa3ec7a6d4ba9ba33aaddce828d26",
    "project_is_delete": false,
    "project_name": "sec_cz_test",
    "security": "internal",
    "ssh_url_to_repo": "git@repo.com:80ffa3ec7a6d4ba9ba33aaddce828d26/G001/GPublic01.git",
    "star_count": 0,
    "starred": false,
    "status": "0",
    "uuid": "589234dcfd5f4dbfa3dd365c80dd035f",
    "visibility": "private"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

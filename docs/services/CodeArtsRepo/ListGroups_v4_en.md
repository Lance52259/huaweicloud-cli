# ListGroups

This API is used to obtain the list of repository groups.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --all_available
    optional    boolean    query    **Definition**
    All available repository groups.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition**:
    Sorting order. name: name. path: path. id: unique identifier. created_at: creation time. updated_at: update time.
  --owned
    optional    boolean    query    **Definition**
  --search
    optional    string    query    **Definition**
    Search content.
  --sort
    optional    string    query    **Definition**
    Sorting order. asc: ascending. desc: descending
  --starred
    optional    boolean    query    **Definition**
    Favorited or not.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListGroups/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroups/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "all_available": true,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "owned": true,
    "search": "value",
    "sort": "value",
    "starred": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListGroups/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].project_id
    string    **Definition**
    Project ID.
    **Range**
    1–1,000 characters.
  [N].project_name
    string    **Definition**
    Project name.
    **Range**
    1–1,000 characters.
  [N].ancestor_ids.[N]
    array<integer>    **Definition**
    Repository group ID.
  [N].ancestor_names.[N]
    array<string>    **Definition**
    Repository group name.
  [N].develop_mode
    string    **Definition**
    Development mode. Normal: CR.
    **Range**
    1–1,000 characters.
  [N].id
    integer    **Definition**
    Record ID.
  [N].name
    string    **Definition**
    Name.
    **Range**
    1–1,000 characters.
  [N].path
    string    **Definition**
    Path.
    **Range**
    1–1,000 characters.
  [N].group_level
    integer    **Definition**
    Repository group level.
  [N].description
    string    **Definition**
    Description.
    **Range**
    1–1,000 characters.
  [N].subgroup_count
    integer    **Definition**
    Number of child repository groups.
  [N].project_count
    integer    **Definition**
    Number of repositories.
  [N].group_role
    integer    **Definition**
    Repository group role.
  [N].group_members_count
    integer    **Definition**
    Number of members in a repository group.
  [N].descendant_type
    string    **Definition**
    Type.
    **Range**
    1–1,000 characters.
  [N].visibility_level
    integer    **Definition**
    Visibility: 0 or 20.
  [N].visibility
    string    **Definition**
    Visibility: private or public.
    **Range**
    1–1,000 characters.
  [N].is_project_admin
    integer    **Definition**
    Whether the user is the project creator.
  [N].is_group_creator
    integer    **Definition**
    Whether the user is the creator of a repository group.
  [N].is_repo_creator
    integer    **Definition**
    Whether the user is the repository creator.
  [N].lfs_enabled
    boolean    **Definition**
    LFS enabled or not.
  [N].full_name
    string    **Definition**
    Full name.
    **Range**
    1–1,000 characters.
  [N].full_path
    string    **Definition**
    Full path.
    **Range**
    1–1,000 characters.
  [N].item_type
    string    **Definition**
    Item type.
    **Range**
    1–1,000 characters.
  [N].parent_id
    integer    **Definition**
    Parent repository group ID.
  [N].my_role.id
    integer    **Definition:**
    Record ID.
  [N].my_role.access_level
    integer    **Definition**
    Role.
  [N].my_role.role_namecn
    string    **Definition:**
    Role name in Chinese.
    **Value range:**
    1 to 1,000 characters.
  [N].my_role.role_namen
    string    **Definition:**
    Role name in English.
    **Value range:**
    1 to 1,000 characters.
  [N].my_role.source_id
    integer    **Definition:**
    Resource ID.
  [N].my_role.source_type
    string    **Definition:**
    Resource type.
    **Value range:** Group project
    1 to 1,000 characters.
  [N].my_role.user_id
    integer    **Definition:**
    User ID.
  [N].my_role.notification_level
    integer    **Definition:**
    Notification.
  [N].my_role.created_at
    string    **Definition:**
    Creation time.
    **Value range:**
    1 to 1,000 characters.
  [N].my_role.updated_at
    string    **Definition:**
    Update time.
    **Value range:**
    1 to 1,000 characters.
  [N].my_role.is_project_admin
    integer    **Definition:**
    Whether the user is the project creator.
  [N].my_role.is_group_creator
    integer    **Definition:**
    Whether the user is the creator of a repository group.
  [N].my_role.is_repo_creator
    integer    **Definition:**
    Whether the user is the repository creator.
  [N].my_role.role_show_flag
    integer    **Definition:**
    Role display.
  [N].members
    integer    **Definition**
    Member.
  [N].web_url
    string    **Definition**
    URL.
    **Range**
    1–1,000 characters.
  [N].created_at
    string    **Definition**
    Creation time.
    **Range**
    1–1,000 characters.
  [N].sub_group_count
    integer    **Definition**
    Number of child repository groups.
  [N].last_owner
    boolean    **Definition**
    Whether the user is the last owner.
  [N].starred
    boolean    **Definition**
    Favorited or not.
  [N].roles.[N].role_id
    string    **Definition**
    Role ID.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].roles.[N].role_name
    string    **Definition**
    Role name.
    **Range**
    The value must contain 1 to 1,000 characters.
  [N].roles.[N].role_chinese_name
    string    **Definition**
    Role name (CN).
    **Range**
    The value must contain 1 to 1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "ancestor_ids": [
      2111921555
    ],
    "ancestor_names": [
      "te"
    ],
    "created_at": "2025-06-20T22:32:56+08:00",
    "description": null,
    "develop_mode": "normal",
    "full_name": "te",
    "full_path": "te",
    "id": 2111921555,
    "item_type": "Group",
    "last_owner": true,
    "lfs_enabled": true,
    "members": 2,
    "my_role": {
      "access_level": 50,
      "created_at": "2025-06-20T22:32:56+08:00",
      "id": 1084102,
      "is_group_creator": 1,
      "is_project_admin": 1,
      "is_repo_creator": 0,
      "notification_level": 3,
      "role_namecn": "Project administrator",
      "role_namen": "project_admin",
      "role_show_flag": 6,
      "source_id": 2111921555,
      "source_type": "Namespace",
      "updated_at": "2025-06-20T22:32:56+08:00",
      "user_id": 7574
    },
    "name": "te",
    "parent_id": 2111919908,
    "path": "te",
    "project_count": 0,
    "project_id": "c65b44ca43b04961860e728cb91acfc6",
    "project_name": "Scrum_ltest_sync",
    "roles": [
      {
        "role_chinese_name": "Project manager",
        "role_id": "0216124c276042859cc6124e468a0438",
        "role_name": "Project manager"
      }
    ],
    "starred": false,
    "sub_group_count": 0,
    "visibility": "public",
    "web_url": null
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

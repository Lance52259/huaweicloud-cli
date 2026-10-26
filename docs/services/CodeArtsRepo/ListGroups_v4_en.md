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

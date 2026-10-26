# CreateMergeRequestDiscussion

This API is used to create merge request review comments.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/discussions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --body
    required    string    body    **Definition**
    Comment content.
  --assignee_id
    optional    string    body    **Definition**
    Review comment assignee ID.
  --line_types
    optional    string    body    **Definition**
    Review comment line type (required for code line comments).
  --position.base_sha
    optional    string    body    **Definition**
    Basic SHA value.
  --position.head_sha
    optional    string    body    **Definition**
    Latest SHA value.
  --position.new_line
    optional    integer    body    **Definition**
    New file line No.
  --position.new_path
    optional    string    body    **Definition**
    New file path.
  --position.old_line
    optional    integer    body    **Definition**
    Old file line No.
  --position.old_path
    optional    string    body    **Definition**
    Old file path.
  --position.position_type
    optional    string    body    **Definition**
    File type.
  --position.start_sha
    optional    string    body    **Definition**
    Start SHA value.
  --proposer_id
    optional    string    body    **Definition**
    Reviewer.
  --review_categories
    optional    string    body    **Definition**
    Review comment type.
  --review_modules
    optional    string    body    **Definition**
    Review comment module.
  --severity
    optional    string    body    **Definition**
    Review comment severity.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "assignee_id": "value",
    "body": "value",
    "line_types": "value",
    "position": {
      "base_sha": "value",
      "head_sha": "value",
      "new_line": 1,
      "new_path": "value",
      "old_line": 1,
      "old_path": "value",
      "position_type": "value",
      "start_sha": "value"
    },
    "proposer_id": "value",
    "review_categories": "value",
    "review_modules": "value",
    "severity": "value"
  },
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo CreateMergeRequestDiscussion/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "a_mode": 100644,
  "added_lines": 1,
  "archived": false,
  "assignee": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "b_mode": 100644,
  "deleted_file": false,
  "diff_file": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
  "id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
  "individual_note": false,
  "merge_request_version_params": {},
  "new_file": false,
  "noteable_type": "MergeRequest",
  "notes": [
    {
      "archived": false,
      "assignee": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "author": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "body": "test",
      "created_at": "2025-01-06T14:54:43+08:00",
      "diff": "@@ -20 +11 @@\\n\\\\ No newline at end of file\\n+# mr_test\\n",
      "diff_file": "README.md",
      "discussion_id": "3da6d31d0b3d426de6b183d604de50b6b972d87c",
      "from_robot": false,
      "id": 1399939,
      "is_outdated": false,
      "is_reply": false,
      "moderation_result": true,
      "moderation_status": 0,
      "moderation_time": 1736146483268,
      "noteable_id": 1242586,
      "noteable_iid": 1,
      "noteable_type": "MergeRequest",
      "position": {
        "base_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c",
        "head_sha": "2032553aab2bbe1855687885da9165412b3fa3a4",
        "new_line": 1,
        "new_path": "README.md",
        "old_path": "README.md",
        "position_type": "text",
        "start_sha": "cdb34fb2431d57aaf6701b4026425acde1d8a84c"
      },
      "proposer": {
        "avatar_url": null,
        "email": "7806db92698840d794a70e53e1295cb7@example.com",
        "id": 1130646,
        "name": "example_name",
        "name_cn": "example_name",
        "nick_name": "example_name",
        "state": "active",
        "tenant_name": "example_name",
        "username": "7806db92698840d794a70e53e1295cb7",
        "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
      },
      "repository": "07c8683c4bb0445393c5eab0ea354003/mr_test",
      "resolvable": true,
      "resolved": false,
      "review_categories_cn": null,
      "review_categories_en": null,
      "severity": "suggestion",
      "severity_cn": "Suggestion",
      "severity_en": "Suggestion",
      "system": false,
      "type": "DiffNote",
      "updated_at": "2025-01-06T14:54:43+08:00"
    }
  ],
  "proposer": {
    "avatar_url": null,
    "email": "7806db92698840d794a70e53e1295cb7@example.com",
    "error_message": null,
    "id": 1130646,
    "name": "example_name",
    "name_cn": "example_name",
    "nick_name": "example_name",
    "service_license_status": 1,
    "state": "active",
    "tenant_name": "example_name",
    "username": "7806db92698840d794a70e53e1295cb7",
    "web_url": "https://example.com/7806db92698840d794a70e53e1295cb7"
  },
  "removed_lines": 1,
  "repository_full_path": "07c8683c4bb0445393c5eab0ea354003/mr_test",
  "repository_id": 2663641,
  "resolved": false,
  "review_categories_cn": null,
  "review_categories_en": null,
  "severity": "suggestion",
  "severity_cn": "Suggestion",
  "severity_en": "Suggestion"
}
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

# ListPersonalRecentPushEvents

This API is used to query the latest N commit activities.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/recent-push-events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    optional    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
  --size
    optional    integer    query    **Definition**:
    Obtained quantity
```

## Examples

```bash
hcloud CodeArtsRepo ListPersonalRecentPushEvents/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].author.id
    integer    **Definition**:
    User ID
    **Constraints**:
    N/A
  [N].author.username
    string    **Definition**:
    Username
    **Constraints**:
    N/A
  [N].repository.id
    integer    **Definition:**
    Repository ID.
  [N].repository.description
    string    **Definition:**
    Repository description.
  [N].repository.name
    string    **Definition:**
    Repository name.
  [N].repository.name_with_namespace
    string    **Definition:**
    Repository full name.
  [N].repository.path
    string    **Definition:**
    Repository path.
  [N].repository.path_with_namespace
    string    **Definition:**
    Complete repository path.
  [N].repository.created_at
    string    **Definition:**
    Creation time.
  [N].repository.updated_at
    string    **Definition:**
    Update time.
  [N].repository.archived
    boolean    **Definition:**
    Archived or not.
  [N].repository.ssh_url_to_repo
    string    **Definition:**
    Repository SSH address.
  [N].repository.http_url_to_repo
    string    **Definition:**
    HTTP address of the repository.
  [N].repository.project_id
    string    **Definition:**
    Repository project ID.
  [N].repository.project_name
    string    **Definition:**
    Repository project name.
  [N].repository.develop_mode
    string    **Definition:**
    Repository development mode.
    **Value range:**
    - **normal**
    - **CR**
  [N].repository.moderation_result
    boolean    **Definition:**
    Review status.
  [N].push_data.commit_count
    integer    **Definition**
    Number of commits.
  [N].push_data.action
    string    **Definition**
    Operation type.
  [N].push_data.ref_type
    string    **Definition**
    Ref type.
  [N].push_data.commit_from
    string    **Definition**
    Source commit.
  [N].push_data.commit_to
    string    **Definition**
    Target commit.
  [N].push_data.ref
    string    **Definition**
    Branch.
  [N].push_data.commit_title
    string    **Definition**
    Commit title.
  [N].created_at
    string    **Definition**:
    Creation time
    **Constraints**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "author": {
      "id": 9124,
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "created_at": "2025-08-21T16:26:40+08:00",
    "push_data": {
      "action": "created",
      "commit_count": 1,
      "commit_from": null,
      "commit_title": "Initial commit",
      "commit_to": "a05a676d75dd58499f2b2e2d2c9f72aa4ba5d715",
      "ref": "master",
      "ref_type": "branch"
    },
    "repository": {
      "archived": false,
      "created_at": "2025-08-21T16:26:35+08:00",
      "description": "",
      "develop_mode": "CR",
      "http_url_to_repo": "https:/test.com/75f271c4b55545ba9c65ab37206eb968/123111.git",
      "id": 2112044670,
      "moderation_result": true,
      "name": "123111",
      "name_with_namespace": "75f271c4b55545ba9c65ab37206eb968 / group1 / 123111",
      "path": "123111",
      "path_with_namespace": "75f271c4b55545ba9c65ab37206eb968/123111",
      "project_id": "75f271c4b55545ba9c65ab37206eb968",
      "project_name": "test",
      "ssh_url_to_repo": "git@test.com:75f271c4b55545ba9c65ab37206eb968/123111.git",
      "updated_at": "2025-08-21T16:26:35+08:00"
    }
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

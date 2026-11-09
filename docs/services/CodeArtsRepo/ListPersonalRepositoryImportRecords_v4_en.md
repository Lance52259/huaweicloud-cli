# ListPersonalRepositoryImportRecords

This API is used to view the repository import task list of the current user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/user/repository-import-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --created_after
    optional    string    query    **Definition:**
    Filter those imported after the time.
  --created_before
    optional    string    query    **Definition:**
    Filter those imported before the time.
  --finished_after
    optional    string    query    **Definition:**
    Filter those imported and completed after the time.
  --finished_before
    optional    string    query    **Definition:**
    Filter those imported and completed before the time.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --order_by
    optional    string    query    **Definition:**
    Sorting order.
    **Value range:**
    - **created_at**: Import time.
    - **source_repo_name**: Source repository path.
    - **size**: Source repository capacity.
  --search
    optional    string    query    **Definition:**
    This API is used to search for repositories.
  --sort
    optional    string    query    **Definition:**
    Return sorting.
    - **asc**: Ascending order.
    - **desc**: Descending order.
  --source_type
    optional    string    query    **Definition:**
    Import source.
    **Value range:**
    - **gitee**
    - **self_managed_gitlab**
    - **gitlab**
    - **github**
    - **git**
    - **svn**
    - **coding**
    - **bitbucket**
    - **gerrit**
    - **codeup**
  --state
    optional    string    query    **Definition:**
    Status.
    **Value range:**
    - **finished**: The import is successful.
    - **fail**: The import fails.
    - **importing**: Importing.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "created_after": "value",
    "created_before": "value",
    "finished_after": "value",
    "finished_before": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "search": "value",
    "sort": "value",
    "source_type": "value",
    "state": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListPersonalRepositoryImportRecords/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    integer    **Definition:**
    Primary key ID.
  [N].state
    string    **Definition:**
    Rule name.
    **Constraints:**
    N/A.
    **Value range:**
    - **finished**: The import is successful.
    - **fail**: The import fails.
    - **importing**: Importing.
    **Default value:**
    N/A.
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
  [N].origin_full_name
    string    **Definition:**
    Source repository URL.
  [N].source_url
    string    **Definition:**
    Source repository address.
  [N].source_type
    string    **Definition:**
    Import source.
    **Value range:**
    - **gitee**
    - **self_managed_gitlab**
    - **gitlab**
    - **github**
    - **git**
    - **svn**
    - **coding**
    - **bitbucket**
    - **gerrit**
    - **codeup**
  [N].created_at
    string    **Definition:**
    Import time.
  [N].finished_at
    string    **Definition:**
    Time when the import is complete.
  [N].repository_size
    number    **Definition:**
    Source repository capacity.
  [N].error_message
    string    **Definition:**
    Failure cause.
  [N].target_full_name
    string    **Definition:**
    Repository path.
  [N].target_project_id
    string    **Definition:**
    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": "2025-05-26T10:54:37+08:00",
    "finished_at": "2025-05-26T10:54:39+08:00",
    "id": 2623,
    "origin_full_name": "3fba70fab5864b40bb759b5466f34e87/007",
    "repository": {
      "archived": false,
      "created_at": "2025-05-26T10:54:37+08:00",
      "description": "Description.",
      "develop_mode": "normal",
      "http_url_to_repo": "https://example.com/3fba70fab5864b40bb759b5466f34e87/007test.git",
      "id": 2112032644,
      "moderation_result": true,
      "name": "007test",
      "name_with_namespace": "3fba70fab5864b40bb759b5466f34e87 / 007test",
      "path": "007test",
      "path_with_namespace": "3fba70fab5864b40bb759b5466f34e87/007test",
      "project_id": "3fba70fab5864b40bb759b5466f34e87",
      "project_name": "Scrum0520north7",
      "ssh_url_to_repo": "git@example.com:3fba70fab5864b40bb759b5466f34e87/007test.git",
      "updated_at": "2025-05-26T10:54:37+08:00"
    },
    "repository_size": 0,
    "source_type": "git",
    "source_url": "https://example.com/3fba70fab5864b40bb759b5466f34e87/007.git",
    "state": "finished",
    "target_full_name": "Scrum0520north7/007test",
    "target_project_id": "3fba70fab5864b40bb759b5466f34e87"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

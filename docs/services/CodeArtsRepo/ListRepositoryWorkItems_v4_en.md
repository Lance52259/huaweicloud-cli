# ListRepositoryWorkItems

This API is used to obtain the list of work items in a repository.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/work-items`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --is_ipd
    required    boolean    query    **Definition:**
    Whether the work item is of the IPD project type.
    **Value range:**
    true or false
  --project_id
    required    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --subject
    optional    string    query    **Definition:**
    Keyword for searching work item titles.
    **Value range:**
    1 to 200 characters.
  --target_branch
    optional    string    query    **Definition:**
    Target branch of a merge request. If you want to obtain the list of work items that can be associated with a merge request, this field is required.
    **Constraints:**
    Do not start with hyphen (-), period (.) refs, heads, refs, or remotes. Do not end with . / .lock. Spaces and the following characters are not supported: [ \ < ~ ^ : ? * ! ( ) ' " |
    **Value range:**
    1 to 200 characters.
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "is_ipd": true,
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "subject": "value",
    "target_branch": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryWorkItems/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition:**
    Work item ID.
  [N].subject
    string    **Definition:**
    Work item title.
  [N].sequence
    string    **Definition:**
    Work item ID. This parameter is left empty for Scrum projects.
  [N].tracker.id
    string    **Definition:**
    Property ID.
  [N].tracker.name
    string    **Definition:**
    Attribute name.
  [N].status.id
    string    **Definition:**
    Property ID.
  [N].status.name
    string    **Definition:**
    Attribute name.
  [N].priority.id
    string    **Definition:**
    Property ID.
  [N].priority.name
    string    **Definition:**
    Attribute name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "id": "1096177668293902337",
    "priority": {
      "id": "2",
      "name": "Medium."
    },
    "sequence": "IR20250211809298",
    "status": {
      "id": "1",
      "name": "New."
    },
    "subject": "2",
    "tracker": {
      "id": "7",
      "name": "Story"
    }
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

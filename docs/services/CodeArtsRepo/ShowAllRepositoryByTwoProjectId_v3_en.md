# ShowAllRepositoryByTwoProjectId

This interface is used to obtain the repository list. Fuzzy query is supported. If the project UUID is not specified, fuzzy query by repository name or project name is supported. Otherwise, fuzzy query by repository name is supported.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/{{project_uuid}}/repositories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    Project UUID.
  --page_index
    optional    integer    query    Pagination index, starting from 1.
  --page_size
    optional    integer    query    Specifies the number of records on each page.
  --search
    optional    string    query    Keyword entered for search
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ShowAllRepositoryByTwoProjectId/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowAllRepositoryByTwoProjectId/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_uuid": "value"
  },
  "query": {
    "page_index": 1,
    "page_size": 1,
    "search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ShowAllRepositoryByTwoProjectId/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.repositories.[N].created_at
    string    Created
  result.repositories.[N].creator_name
    string    User name of the creator. If the user is a tenant, the user name is the same as the tenant name.
  result.repositories.[N].domain_name
    string    Tenant name of the creator.
  result.repositories.[N].group_name
    string    Repository group name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group name: Demo00228)
  result.repositories.[N].https_url
    string    URL used when HTTPS is used to clone the repository.
  result.repositories.[N].iam_user_uuid
    string    IAM user UUID of the user.
  result.repositories.[N].is_owner
    integer    Indicates whether the current user is the creator of the warehouse. 1: yes; 0: no
  result.repositories.[N].lfs_size
    string    LFS capacity of the warehouse, in MB. If the capacity is greater than 1024 MB, the unit is GB.
  result.repositories.[N].project_is_deleted
    string    Whether the project is deleted
  result.repositories.[N].project_uuid
    string    Project UUID.
  result.repositories.[N].repository_id
    integer    Warehouse Primary Key ID
  result.repositories.[N].repository_name
    string    Repository name
  result.repositories.[N].repository_size
    string    Total repository capacity = Repository LFS capacity + Git repository capacity. The unit is MB. If the value is greater than 1024 MB, the unit is GB.
  result.repositories.[N].repository_uuid
    string    Repository UUID, which is returned by the CreateRepository API.
  result.repositories.[N].ssh_url
    string    URL used for cloning the repository in SSH mode.
  result.repositories.[N].star
    boolean    Indicates whether the current user adds the warehouse to favorites.
  result.repositories.[N].status
    integer    Warehouse status. 0: The warehouse is successfully created.
    1: The repository is being created.
    2: creation failed
    3: The warehouse is frozen.
    4: The warehouse has been closed.
  result.repositories.[N].updated_at
    string    Update time.
  result.repositories.[N].userRole
    integer    User permission in the repository. The options are as follows: 20: read-only member
    30: common member
    40: administrator
  result.repositories.[N].visibility_level
    integer    Indicates whether the repository is visible. The options are 0 (private repository) and 20 (public repository).
  result.repositories.[N].web_url
    string    Web URL. If you access the URL, the repository details page is displayed.
  result.total
    integer    Total number of repositories.
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "repositories": {
      "created_at": "2019-10-15 09:40:26",
      "creator_name": "devcloud_codehub_l00314597_01",
      "domain_name": "devcloud_codehub_l00314597_01",
      "group_name": "Demo00228",
      "https_url": "https://codehub.alpha.devcloud.inhuawei.com/Demo00228/CreatRepository_2qD5i.git",
      "iam_user_uuid": "a618e34bd5704be3ae3395dfede06041",
      "is_owner": 1,
      "lfs_size": "0.00M",
      "project_is_deleted": "false",
      "project_uuid": "4838955a48e2492bbe44b31bc4c272f6",
      "repository_id": 468480,
      "repository_name": "CreatRepository_2qD5i",
      "repository_size": "0.06M",
      "repository_uuid": "d0457f74cc5b43d989ded7248f71b4e5",
      "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:Demo00228/CreatRepository_2qD5i.git",
      "star": false,
      "status": 0,
      "updated_at": "2019-10-15 09:40:26",
      "userRole": null,
      "visibility_level": 0,
      "web_url": "https://alpha.devcloud.inhuawei.com/codehub/468480/home"
    },
    "total": 14
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

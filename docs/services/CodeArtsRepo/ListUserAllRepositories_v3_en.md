# ListUserAllRepositories

Obtains all warehouse information of a user.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/projects/repositories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page_index
    optional    integer    query    Pagination index, starting from 1.
  --page_size
    optional    integer    query    Specifies the number of records on each page.
  --search
    optional    string    query    Keyword entered for search
```

## Examples

```bash
hcloud CodeArtsRepo ListUserAllRepositories/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
      "created_at": "2019-10-15 11:00:11",
      "creator_name": "devcloud_codehub_l00314597_01",
      "domain_name": "devcloud_codehub_l00314597_01",
      "group_name": "test_new00001",
      "https_url": "https://codehub.alpha.devcloud.inhuawei.com/test_new00001/test.git",
      "iam_user_uuid": "a618e34bd5704be3ae3395dfede06041",
      "is_owner": 1,
      "lfs_size": "0.00M",
      "project_is_deleted": "false",
      "project_uuid": "dc19b3ca6f334ce894a1ec467689797d",
      "repository_id": 468564,
      "repository_name": "test",
      "repository_size": "0.05M",
      "repository_uuid": "0bf1e7ceb5b341318cb72b42901abe54",
      "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:test_new00001/test.git",
      "star": true,
      "status": 0,
      "updated_at": "2019-10-15 11:00:11",
      "userRole": null,
      "visibility_level": 0,
      "web_url": "https://alpha.devcloud.inhuawei.com/codehub/468564/home"
    },
    "total": 29
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

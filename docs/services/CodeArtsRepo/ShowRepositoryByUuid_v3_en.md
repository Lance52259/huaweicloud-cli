# ShowRepositoryByUuid

This interface is used to obtain warehouse information based on the warehouse UUID (returned by the CreateRepository interface). The returned information contains the ID, name, group name, and repository access URL.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `GET /v2/repositories/{{repository_uuid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_uuid
    required    string    path    UUID of the repository.
```

## Examples

```bash
hcloud CodeArtsRepo ShowRepositoryByUuid/v3 --cli-profile=profileName --repository_uuid=value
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
  result.created_at
    string    Created
  result.creator_name
    string    User name of the creator. If the user is a tenant, the user name is the same as the tenant name.
  result.domain_name
    string    Tenant name of the creator.
  result.group_name
    string    Repository group name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group name: Demo00228)
  result.https_url
    string    URL used when HTTPS is used to clone the repository.
  result.iam_user_uuid
    string    IAM user UUID of the user.
  result.is_owner
    integer    Indicates whether the current user is the creator of the warehouse. 1: yes; 0: no
  result.lfs_size
    string    LFS capacity of the warehouse, in MB. If the capacity is greater than 1024 MB, the unit is GB.
  result.project_is_deleted
    string    Whether the project is deleted
  result.project_uuid
    string    Project UUID.
  result.repository_id
    integer    Warehouse Primary Key ID
  result.repository_name
    string    Repository name
  result.repository_size
    string    Total repository capacity = Repository LFS capacity + Git repository capacity. The unit is MB. If the value is greater than 1024 MB, the unit is GB.
  result.repository_uuid
    string    Repository UUID, which is returned by the CreateRepository API.
  result.ssh_url
    string    URL used for cloning the repository in SSH mode.
  result.star
    boolean    Indicates whether the current user adds the warehouse to favorites.
  result.status
    integer    Warehouse status. 0: The warehouse is successfully created.
    1: The repository is being created.
    2: creation failed
    3: The warehouse is frozen.
    4: The warehouse has been closed.
  result.updated_at
    string    Update time.
  result.userRole
    integer    User permission in the repository. The options are as follows: 20: read-only member
    30: common member
    40: administrator
  result.visibility_level
    integer    Indicates whether the repository is visible. The options are 0 (private repository) and 20 (public repository).
  result.web_url
    string    Web URL. If you access the URL, the repository details page is displayed.
  status
    string    Response status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "created_at": "2019-10-15 09:40:27",
    "creator_name": null,
    "domain_name": null,
    "group_name": "Demo00228",
    "https_url": "https://codehub.alpha.devcloud.inhuawei.com/Demo00228/CreatRepository_MI9Af.git",
    "iam_user_uuid": null,
    "is_owner": null,
    "lfs_size": null,
    "project_is_deleted": "false",
    "project_uuid": "4838955a48e2492bbe44b31bc4c272f6",
    "repository_id": 468485,
    "repository_name": "CreatRepository_MI9Af",
    "repository_size": null,
    "repository_uuid": "045ceabb9aea40579d5a759e84fa7f0a",
    "ssh_url": "git@codehub.alpha.devcloud.inhuawei.com:Demo00228/CreatRepository_MI9Af.git",
    "star": null,
    "status": null,
    "updated_at": null,
    "userRole": null,
    "visibility_level": 0,
    "web_url": "https://alpha.devcloud.inhuawei.com/codehub/468485/home"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListProjectMembersV4

Obtaining the Project Member List

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records displayed on each page. A maximum of 100 records can be displayed on each page.
  --offset
    optional    integer    query    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
```

## Examples

```bash
hcloud ProjectMan ListProjectMembersV4 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  members.[N].domain_id
    string    Tenant ID
  members.[N].domain_name
    string    Tenant Name
  members.[N].user_id
    string    Specifies the user ID.
  members.[N].user_name
    string    User Name
  members.[N].user_num_id
    integer    Creator numId
  members.[N].role_id
    integer    Member Role,
    -1: project creator,
    3 project manager,
    4 developers,
    5 test manager,
    6 test personnel,
    7 participant,
    8 viewer,
    9 O&M manager
  members.[N].nick_name
    string    Nickname of the user.
  members.[N].role_name
    string    User Roles
  members.[N].user_type
    string    User type,
    User iam user,
    Federation Account,
  members.[N].forbidden
    integer    Indicates whether the account is disabled. The options are as follows: 1: yes 0: no
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "domain_id": "4e919d73499648e3b0292cd3cbef806a",
      "domain_name": "devcloud_devcloud_test_01",
      "forbidden": 0,
      "nick_name": "My name needs to be very, very long to detect the problem.",
      "role_id": 7,
      "role_name": "Project creator",
      "user_id": "a360371833bf4c558f796fd707b44daf",
      "user_name": "devcloud_devcloud_test_01",
      "user_num_id": 4097,
      "user_type": "User"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

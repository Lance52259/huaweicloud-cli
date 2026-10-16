# ListGroupMembers

This API is used to obtain the list of members that can be added to a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/members/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    integer    path    **Definition**
    Repository group ID, which is the numeric ID next to Group ID on the repository group homepage.
    **Default Value**
    N/A
  --project_id
    required    string    query    **Definition**
    You can call the API used to [[query project list](https://support.huaweicloud.com/en-us/api-projectman/ListProjectsV4.html)](tag:hws)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk)[[query project list](https://support.huaweicloud.com/intl/en-us/api-projectman/ListProjectsV4.html)](tag:hws_hk_ch)[[query project list](https://support.huaweicloud.com/eu/api-projectman/ListProjectsV4.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the unique 32-character UUID of the project.
    **Range**
    A string that can contain 32 characters.
  --access_level
    optional    integer    query    **Definition**
    Access level of members to be filtered. 10: to be reviewed; 20: viewer; 30: developer; 40: administrator; 50: owner
  --join_way
    optional    string    query    **Definition**
    Member adding mode. domain: tenant. normal: common, inherit: inherited.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --query
    optional    string    query    **Definition**
    Member search string.
```

## Examples

1. Run `hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "access_level": 1,
    "join_way": "value",
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "query": "value"
  }
}
```

```bash
hcloud CodeArtsRepo ListGroupMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "access_level": 40,
    "can_remove": true,
    "cn_role_name": "Project manager",
    "current_group_member": true,
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "domain_name": "devcloud_codehub_l00314597_01",
    "group_name": "p_group3",
    "iam_id": "03e2dc950c7441df8d26972e33cadb15",
    "id": 1067730,
    "is_group_creator": false,
    "is_project_admin": false,
    "nick_name": null,
    "path": null,
    "req_role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "req_role_name": "Project manager",
    "role_chinese_name": null,
    "role_id": "42501d8587994fb1ace57dc2bd80a51f",
    "role_name": "Project manager",
    "service_license_status": 1,
    "source_id": 2111919928,
    "user_from": "Project members",
    "user_group_id": null,
    "user_id": 9091,
    "user_name": "03e2dc950c7441df8d26972e33cadb15"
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

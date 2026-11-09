# ListGroupAddableMembers

This API is used to obtain the list of members that can be added to a repository group.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/groups/{{group_id}}/members/addable-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**
    Search content.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListGroupAddableMembers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListGroupAddableMembers/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "project_id": "value",
    "search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListGroupAddableMembers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].iam_id
    string    **Definition**
    IAM ID of the user.
    **Range**
    1–1,000 characters.
  [N].user_id
    string    **Definition**
    User ID.
    **Range**
    1–1,000 characters.
  [N].name
    string    **Definition**
    Username.
    **Range**
    1–1,000 characters.
  [N].nick_name
    string    **Definition**
    User alias.
    **Range**
    1–1,000 characters.
  [N].domain_name
    string    **Definition**
    Tenant name.
    **Range**
    1–1,000 characters.
  [N].domain_id
    string    **Definition**
    Tenant ID.
    **Range**
    1–1,000 characters.
  [N].repo_role_id
    string    **Definition**
    Role ID.
    **Range**
    1–1,000 characters.
  [N].req_role_id
    string    **Definition**
    Project role ID.
    **Range**
    1–1,000 characters.
  [N].repo_role_name
    string    **Definition**
    Role name.
    **Range**
    1–1,000 characters.
  [N].req_role_name
    string    **Definition**
    Project role name.
    **Range**
    1–1,000 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "domain_id": "159b65b41ead484d8ddff250a4731781",
    "domain_name": "devcloud_codehub_l00314597_01",
    "iam_id": "7be75ff77809436bb8acb031a7640098",
    "name": "7be75ff77809436bb8acb031a7640098",
    "nick_name": null,
    "repo_role_id": "c58e56f8e8684d2e83f48b8674485de7",
    "repo_role_name": "Committer",
    "req_role_id": "c58e56f8e8684d2e83f48b8674485de7",
    "req_role_name": "Committer",
    "user_id": null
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

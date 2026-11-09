# ListMergeRequestApprovers

This API is used to obtain the approver list of an MR.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/approval-approvers`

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
  --source_branch
    required    string    query    **Definition**
    Target branch. Branch to which the changed code belongs when an MR is created.
  --target_branch
    required    string    query    **Definition**
    Target branch. Branch to which the code is to be merged when an MR is created.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --merge_request_iid
    optional    integer    query    **Definition**
    MR IID.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
  --search
    optional    string    query    **Definition**
    Query keyword for fuzzy match, such as username, user alias, and tenant name.
  --target_repository_id
    optional    string    query    **Definition**
    Target repository ID. Repository to which the code is to be merged when an MR is created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "merge_request_iid": 1,
    "offset": 1,
    "search": "value",
    "source_branch": "value",
    "target_branch": "value",
    "target_repository_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestApprovers/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  required_approvers_list.[N]
    array<object>    **Definition**
    List of mandatory approvers.
    **Range**
    N/A.
  optional_approvers_list.[N]
    array<object>    **Definition**
    List of optional approvers.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "optional_approvers_list": [
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9124,
        "name": "dev_test",
        "name_cn": "dev_test",
        "nick_name": "dev",
        "state": "active",
        "tenant_name": "test_tenant",
        "username": "c369c68f1ff84679b5a8ed904d8bff1c",
        "web_url": ""
      },
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9125,
        "name": "dev_test1",
        "name_cn": "dev_test1",
        "nick_name": "dev1",
        "state": "active",
        "tenant_name": "test_tenant1",
        "username": "c369c68f1ff84679b5a8ed904d8bff11",
        "web_url": ""
      }
    ]
  },
  {
    "required_approvers_list": [
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9126,
        "name": "dev_test2",
        "name_cn": "dev_test2",
        "nick_name": "dev2",
        "state": "active",
        "tenant_name": "test_tenant2",
        "username": "c369c68f1ff84679b5a8ed904d8bff12",
        "web_url": ""
      },
      {
        "avatar_path": "",
        "avatar_url": "",
        "email": "",
        "error_message": "",
        "has_permission": true,
        "id": 9127,
        "name": "dev_test3",
        "name_cn": "dev_test3",
        "nick_name": "dev3",
        "state": "active",
        "tenant_name": "test_tenant3",
        "username": "c369c68f1ff84679b5a8ed904d8bff13",
        "web_url": ""
      }
    ]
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

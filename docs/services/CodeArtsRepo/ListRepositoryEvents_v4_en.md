# ListRepositoryEvents

This API is used to obtain repository dynamics. (Only dynamic push available now)

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/events`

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
  --after
    optional    string    query    **Definition**
    End date.
  --author_id
    optional    integer    query    **Definition**
    Operator ID.
  --before
    optional    string    query    **Definition**
    Start date.
  --filter
    optional    string    query    **Definition**
    Dynamic type.
    **Constraints**
    - all: indicates all.
    - push: indicates the push.
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListRepositoryEvents/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListRepositoryEvents/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "repository_id": 1
  },
  "query": {
    "after": "value",
    "author_id": 1,
    "before": "value",
    "filter": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListRepositoryEvents/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N]
    array<object>    **Definition**
    Push dynamics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "action_name": "pushed new",
    "author": {
      "avatar_url": "",
      "id": 9124,
      "name": "dev_test",
      "name_cn": "dev_test",
      "nick_name": "dev",
      "state": "active",
      "tenant_name": "test_tenant",
      "username": "c369c68f1ff84679b5a8ed904d8bff1c"
    },
    "author_id": 9124,
    "author_username": "c369c68f1ff84679b5a8ed904d8bff1c",
    "created_at": "2024-08-21T06:21:22Z",
    "push_data": {
      "action": "created",
      "commit_count": 0,
      "commit_from": null,
      "commit_title": null,
      "commit_to": "17933c207b320a74dc10af80e0d9d9720a90dd5e",
      "ref": "asdsada#fasdasda",
      "ref_type": "branch"
    },
    "repository_id": 2111694664,
    "repository_name": "lhtest00002/RepoProtal"
  }
]
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CH.00000001",
  "error_msg": "User authentication info not found."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CH.00401008",
  "error_msg": "Insufficient permissions. Apply for the required permissions and try again."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CH.00402000",
  "error_msg": "The repository does not exist. Check and try again."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

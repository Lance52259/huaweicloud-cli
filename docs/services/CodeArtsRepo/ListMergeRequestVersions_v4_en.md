# ListMergeRequestVersions

This API is used to obtain the history versions list of file change.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --merge_request_iid
    required    integer    path    **Definition**
    MR internal ID (IID).
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of returned records.
  --offset
    optional    integer    query    **Definition**
    Offset, which starts from 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo ListMergeRequestVersions/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ListMergeRequestVersions/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo ListMergeRequestVersions/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition**:
    Diff primary key ID
  head_commit_sha
    string    **Definition**:
    Head commit node
  base_commit_sha
    string    **Definition**:
    Base commit node
  start_commit_sha
    string    **Definition**
    Start commit node.
  created_at
    string    **Definition**:
    Creation time
  merge_request_id
    integer    **Definition**:
    MR primary key ID
  state
    string    **Definition**:
    Status
  real_size
    string    **Definition**:
    Diff size
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "base_commit_sha": "726e1f18234af14f6a154e0c7f6c2d430f73dc8c",
    "created_at": "2025-08-07T14:29:41+08:00",
    "head_commit_sha": "726e1f18234af14f6a154e0c7f6c2d430f73dc8c",
    "id": 5336,
    "merge_request_id": 76882,
    "real_size": 5,
    "start_commit_sha": "3015d9cfac5f67bd16dd1dbb4db5a51d689b8010",
    "state": "collected"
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

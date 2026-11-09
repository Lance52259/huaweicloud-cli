# ShowBlobs

This API is used to obtain file content.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/blobs`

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
  --blob_id
    required    string    query    **Definition**
    Blob file ID. You can call the API used to [[query file information of a repository](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws)[[query file information of a repository](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws_hk)[[query file information of a repository](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListFilesByQuery.html)](tag:hws_hk_ch)[[query file information of a repository](https://support.huaweicloud.com/eu/api-codeartsrepo/ListFilesByQuery.html)](tag:hws_eu)[query file information of a repository](tag:hcs,hcs_sm) to query the file information of a repository to obtain the ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud CodeArtsRepo ShowBlobs/v4 --cli-profile=profileName --repository_id=1 --blob_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    **Definition**
    File size (in bytes).
    **Constraints**
    N/A.
  encoding
    string    **Definition**
    File encoding mode.
    **Constraints**
    - Base64.
  content
    string    **Definition**
    File content encoded using Base64.
    **Constraints**
    N/A.
  blob_id
    string    **Definition**:
    Blog file ID
    **Constraints**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "blob_id": "63c469b50f8a4f2c2e734c05cab664939ffe5256",
    "content": "MTIzZGFkc+aYr+aYrw==",
    "encoding": "base64",
    "size": 13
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

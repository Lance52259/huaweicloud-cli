# ShowCommitCommentsByLine

This API is used to obtain the review comments of a single submitted file on a code page.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/commits/{{sha}}/comments-by-line`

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
  --sha
    required    string    path    **Definition**
    Commit ID.
```

## Examples

```bash
hcloud CodeArtsRepo ShowCommitCommentsByLine/v4 --cli-profile=profileName --repository_id=1 --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].new.[N].discussions.[N]
    array<object>    Response body for the MR review comment
  [N].new.[N].line
    integer    **Definition**
    Line No.
  [N].new.[N].type
    string    **Definition**:
    Line type
    **Value range**:
    old: deleted line on the left
    new: added line on the right
    unchanged-l: unchanged line on the left
    unchanged-r: unchanged line on the right
  [N].old.[N].discussions.[N]
    array<object>    Response body for the MR review comment
  [N].old.[N].line
    integer    **Definition**
    Line No.
  [N].old.[N].type
    string    **Definition**:
    Line type
    **Value range**:
    old: deleted line on the left
    new: added line on the right
    unchanged-l: unchanged line on the left
    unchanged-r: unchanged line on the right
  [N].path
    string    **Definition**
    File name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"success"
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

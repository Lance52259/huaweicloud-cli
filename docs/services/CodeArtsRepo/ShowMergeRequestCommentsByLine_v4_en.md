# ShowMergeRequestCommentsByLine

This API is used to obtain review comments of a single file on the file change page of a merge request.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/merge-requests/{{merge_request_iid}}/comments-by-line`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --base_sha
    optional    string    query    **Definition**
    Common reference point of the source branch and target branch in an MR.
    **Range**
    A SHA-1 string of 40 characters.
  --head_sha
    optional    string    query    **Definition**
    Commit point to which the source branch directs in an MR.
    **Range**
    A SHA-1 string of 40 characters.
  --line
    optional    integer    query    **Definition**
    Obtain review comments for a specific line. (Use the line number on the right margin to mark an added or unchanged line. Use the line number on the left margin to mark a deleted line.)
  --path
    optional    string    query    **Definition**
    File path.
    **Range**
    1–100,000 characters.
  --start_sha
    optional    string    query    **Definition**
    In an MR, the first commit point in the direction starting from the common reference point to the source branch.
    **Range**
    A SHA-1 string of 40 characters.
  --view
    optional    string    query    **Definition**
    Whether to return only basic information.
    **Range**
    - **basic**: returns basic information (recommended).
    - **sample**: returns additional information such as code snippets.
  --with_commit_comments
    optional    boolean    query    **Definition**
    Whether to return comments added on the code tab page.
    **Range**
    - **true**: returns comments added on the code tab page.
    - **false**: not processing.
```

## Examples

1. Run `hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "merge_request_iid": 1,
    "repository_id": 1
  },
  "query": {
    "base_sha": "value",
    "head_sha": "value",
    "line": 1,
    "path": "value",
    "start_sha": "value",
    "view": "value",
    "with_commit_comments": true
  }
}
```

```bash
hcloud CodeArtsRepo ShowMergeRequestCommentsByLine/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

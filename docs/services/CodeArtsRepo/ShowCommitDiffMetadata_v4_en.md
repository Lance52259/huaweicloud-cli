# ShowCommitDiffMetadata

This API is used to obtain the file change metadata introduced by a commit.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/commits/diff-metadata`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --sha
    required    string    query    **Definition**
    Branch name, tag name, or commit ID.
```

## Examples

```bash
hcloud CodeArtsRepo ShowCommitDiffMetadata/v4 --cli-profile=profileName --repository_id=1 --sha=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "added_lines": 0,
  "change_file_count": 1,
  "change_line_count": 1,
  "diff_refs": null,
  "diffs": [
    {
      "a_mode": "100644",
      "added_lines": 0,
      "b_mode": "0",
      "binary": null,
      "blob_id": null,
      "collapsed": null,
      "deleted_file": false,
      "diff": null,
      "file_path": "test",
      "file_type": null,
      "line_count": null,
      "new_file": true,
      "new_path": "date2",
      "old_path": "date2",
      "removed_lines": 1,
      "renamed_file": false,
      "too_large": null
    }
  ],
  "removed_lines": 1,
  "too_large": false
}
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

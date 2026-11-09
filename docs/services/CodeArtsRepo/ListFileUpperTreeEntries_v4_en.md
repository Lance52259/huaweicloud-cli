# ListFileUpperTreeEntries

This API is used to obtain the upper-level tree structure of the current file.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `GET /v4/repositories/{{repository_id}}/repository/upper-files-tree`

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
  --file_path
    optional    string    query    **Definition**
    File path.
    **Range**
    1–10,000 characters.
  --ref_name
    optional    string    query    **Definition:**
    Branch or tag name.
    **Constraints:**
    Do not start with hyphen (-), period (.) refs, heads, refs, or remotes. Do not end with . / .lock. Spaces and the following characters are not supported: [ \ < ~ ^ : ? * ! ( ) ' " |
    **Value range:**
    1 to 200 characters.
    **Default value:**
    Default branch of the repository.
```

## Examples

```bash
hcloud CodeArtsRepo ListFileUpperTreeEntries/v4 --cli-profile=profileName --repository_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].id
    string    **Definition**
    Commit ID.
    **Range**
    N/A
  [N].name
    string    **Definition**
    File name.
    **Range**
    N/A
  [N].type
    string    **Definition**
    File structure.
    **Range**
    - commit: sub-module.
    - tree: directory.
    - blob: file
  [N].path
    string    **Definition**
    File path.
    **Range**
    N/A
  [N].level
    integer    **Definition**
    Current directory level.
    **Range**
    N/A
  [N].isShownDropDown
    boolean    **Definition**
    Whether to drop down.
    **Range**
    - false: no.
    - true: yes.
  [N].folder
    boolean    **Definition**
    Whether a file is collapsed.
    **Range**
    - false: no.
    - true: collapsed.
  [N].submodule_link
    string    **Definition**
    Submodule connection.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "children": null,
    "folder": false,
    "id": "39f26b16fdff0242abc4ac3022cb0f1f88c6a523",
    "isShownDropDown": false,
    "level": -1,
    "name": "123",
    "path": "123",
    "submodule_link": null,
    "type": "tree"
  },
  {
    "children": null,
    "folder": false,
    "id": "624c18a4353c2789ada229459ae1aa2f47f3d2dc",
    "isShownDropDown": false,
    "level": -1,
    "name": "1234",
    "path": "1234",
    "submodule_link": null,
    "type": "tree"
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

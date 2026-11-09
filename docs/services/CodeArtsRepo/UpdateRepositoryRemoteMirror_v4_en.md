# UpdateRepositoryRemoteMirror

This API is used to update repository mirror information.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/remote-mirror`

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
  --endpoint_uuid
    optional    string    body    **Definition**:
    UUID of a branch point
    **Value range**:
    N/A
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --mirroring_enabled
    optional    boolean    body    **Definition**:
    Enable scheduled synchronization
    **Value range**:
    - true: scheduled synchronization is disabled.
    - false: scheduled synchronization is enabled.
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --sync_branch_type
    optional    string    body    **Definition**:
    Branch synchronization
    **Value range**:
    - all: synchronize all branches.
    - default: synchronize the default branch.
    **Constraints**:
    N/A
    **Default value**:
    N/A
  --url
    optional    string    body    **Definition**:
    Source repository address.
    **Value range**:
    N/A
    **Constraints**:
    Start with http:// or https://
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "endpoint_uuid": "string",
    "mirroring_enabled": true,
    "sync_branch_type": "all",
    "url": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryRemoteMirror/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  url
    string    **Definition**:
    Source repository address
    **Constraints**:
    N/A
  mirroring_enabled
    boolean    **Definition**:
    Enable scheduled synchronization
    **Value range**:
    - true: scheduled synchronization is disabled.
    - false: scheduled synchronization is enabled.
    **Constraints**:
    N/A
  endpoint_uuid
    string    **Definition**:
    UUID of a branch point
    **Constraints**:
    N/A
  sync_branch_type
    string    **Definition**:
    Branch synchronization
    **Value range**:
    - all: synchronize all branches.
    - default: synchronize the default branch.
    **Constraints**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_uuid": "dd19c11ea8464520bc8de7cbdf4418a8",
  "mirroring_enabled": true,
  "sync_branch_type": "all",
  "url": "https://gitee.com/mars167/git-flow-test.git"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

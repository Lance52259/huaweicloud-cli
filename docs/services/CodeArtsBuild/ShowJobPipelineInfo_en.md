# ShowJobPipelineInfo

This API is used to obtain build task information in a pipeline.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{job_id}}/pipeline-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --all
    optional    string    query    Enter true or false to specify whether all parameters are returned.
  --check_param_used
    optional    string    query    Remove unused parameters.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobPipelineInfo --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.scms.[N].branch
    string    Branch
  result.scms.[N].url
    string    Code Repository Address
  result.scms.[N].repo_id
    string    Specifies the Repo ID.
  result.scms.[N].web_url
    string    HTTP address of the code repository
  result.scms.[N].scm_type
    string    Repository type, such as Repo or GitHub.
  result.scms.[N].is_auto_build
    boolean    Indicates whether to automatically build.
  result.scms.[N].enable_git_lfs
    boolean    Whether to enable gitlfs
  result.scms.[N].build_type
    string    Build Type
  result.scms.[N].depth
    string    Clone Depth
  result.scms.[N].end_point_id
    string    endpointId
  result.scms.[N].source
    string    source
  result.scms.[N].group_name
    string    Repo grouping
  result.scms.[N].repo_name
    string    Repo name
  result.parameters.[N].region
    string    Region.
  result.parameters.[N].language
    string    Language.
  result.parameters.[N].name
    string    Name.
  result.parameters.[N].params.[N].name
    string    Parameter name.
  result.parameters.[N].params.[N].value
    string    Parameter value.
  result.job_name
    string    Task name.
  result.job_name_massage
    string    Task name information.
  result.job_name_regex
    string    Regular expression of the task name.
  result.source_code
    string    Source code
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_name": "testJobName",
    "job_name_massage": "Enter a maximum of 115 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.",
    "job_name_regex": "",
    "parameters": {
      "name": "hudson.model.StringParameterDefinition",
      "params": [
        {
          "name": "name",
          "value": "codeBranch"
        }
      ]
    },
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": "1",
        "group_name": "b4d3971c3988463b865f6f920846149e/aaa",
        "is_auto_build": false,
        "repo_id": "2111898074",
        "repo_name": "Unit",
        "scm_type": "codehub",
        "url": "git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:b4d3971c3988463b865f6f920846149e/aaa/Unit.git",
        "web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111898074/home"
      }
    ],
    "source_code": "codeci"
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

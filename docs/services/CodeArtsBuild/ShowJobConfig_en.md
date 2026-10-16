# ShowJobConfig

Obtaining Build Task Details (Version 1)

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/{{job_id}}/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --job_id
    required    string    path    ID of the created task [Obtaining the build task list of the project] (https://support.huaweicloud.com/api-codeci/ShowJobListByProjectId.html);
    A 32-digit string of digits and letters at the end of the browser URL when you edit the build task.
  --get_all_params
    optional    string    query    Enter true or false to specify whether all parameters are returned.
```

## Examples

```bash
hcloud CodeArtsBuild ShowJobConfig --cli-profile=profileName --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.arch
    string    Architecture Using Machines
  result.project_id
    string    ID of the project to which the build task belongs.
  result.job_name
    string    Task Name
  result.auto_update_sub_module
    string    Indicates whether to automatically update submodules.
  result.flavor
    string    Executor Specifications
  result.parameters.[N].name
    string    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  result.parameters.[N].params.[N].name
    string    Parameter Field Name
  result.parameters.[N].params.[N].value
    string    Parameter Field Value
  result.parameters.[N].params.[N].limits.[N].disable
    string    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  result.parameters.[N].params.[N].limits.[N].display_name
    string    Name of a parameter.
  result.parameters.[N].params.[N].limits.[N].name
    string    Parameter
  result.group_id
    string    Task Group id
  result.timeout.limit
    string    Timeout value
  result.timeout.unit
    string    Timeout time unit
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
  result.steps.[N].properties.{*}
    object    Specific Construction Procedure
  result.steps.[N].module_id
    string    Indicates the ID of the building module.
  result.steps.[N].name
    string    Building Module Name
  result.steps.[N].version
    string    Build version
  result.steps.[N].enable
    boolean    Whether to enable this feature.
  result.host_type
    string    Host Type
  result.build_config_type
    string    Configuration Type
  result.build_if_code_updated
    boolean    Submitting the code triggers the build switch
  result.triggers.[N].parameters.[N].name
    string    Parameter Name
  result.triggers.[N].parameters.[N].value
    string    Parameter Value
  result.triggers.[N].name
    string    Trigger type
  error
    string    An error message is returned.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "arch": "x86-64",
    "auto_update_sub_module": "false",
    "flavor": "2u8g",
    "host_type": "devcloud",
    "job_name": "oychap213i2",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": null,
            "name": "name",
            "value": "codeBranch"
          },
          {
            "limits": null,
            "name": "type",
            "value": "normalparam"
          },
          {
            "limits": null,
            "name": "defaultValue",
            "value": "master"
          },
          {
            "limits": null,
            "name": "description",
            "value": "Code branch, predefined parameters"
          },
          {
            "limits": null,
            "name": "deletion",
            "value": "false"
          },
          {
            "limits": null,
            "name": "defaults",
            "value": "true"
          },
          {
            "limits": null,
            "name": "staticVar",
            "value": "false"
          },
          {
            "limits": null,
            "name": "sensitiveVar",
            "value": "false"
          }
        ]
      }
    ],
    "project_id": "a287e712be6c404ca26e5f69040fa12b",
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": "1",
        "end_point_id": null,
        "is_auto_build": false,
        "repo_id": "2111746211",
        "scm_type": "codehub",
        "source": null,
        "url": "git@codehub.devcloud.cn-north-7.ulanqab.huawei.com:soso-test00001/an.git",
        "web_url": "https://devcloud.cn-north-7.ulanqab.huawei.com/codehub/2111746211/home"
      }
    ],
    "steps": null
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

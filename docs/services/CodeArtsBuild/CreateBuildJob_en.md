# CreateBuildJob

Creating a Build Job

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/jobs/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --arch
    required    string    body    Architecture Using Machines
  --job_name
    required    string    body    Task Name
  --project_id
    required    string    body    ID of the project to which the build task belongs.
  --steps.[N].module_id
    required    string    body    Indicates the ID of the building module.
  --steps.[N].name
    required    string    body    Building Module Name
  --auto_update_sub_module
    optional    string    body    Indicates whether to automatically update submodules.
  --build_config_type
    optional    string    body    Configuration Type
  --build_if_code_updated
    optional    boolean    body    Submitting the code triggers the build switch
  --flavor
    optional    string    body    Executor Specifications
  --group_id
    optional    string    body    Task Group id
  --host_type
    optional    string    body    Host Type
  --parameters.[N].name
    optional    string    body    Parameter definition name. The default value is hudson.model.StringParameterDefinition.
  --parameters.[N].params.[N].limits.[N].disable
    optional    string    body    Indicates whether the configuration takes effect. The default value is 0, indicating that the configuration takes effect.
  --parameters.[N].params.[N].limits.[N].display_name
    optional    string    body    Name of a parameter.
  --parameters.[N].params.[N].limits.[N].name
    optional    string    body    Parameter
  --parameters.[N].params.[N].name
    optional    string    body    Parameter Field Name
  --parameters.[N].params.[N].value
    optional    string    body    Parameter Field Value
  --scms.[N].branch
    optional    string    body    Branch
  --scms.[N].build_type
    optional    string    body    Build Type
  --scms.[N].depth
    optional    string    body    Clone Depth
  --scms.[N].enable_git_lfs
    optional    boolean    body    Whether to enable gitlfs
  --scms.[N].end_point_id
    optional    string    body    endpointId
  --scms.[N].group_name
    optional    string    body    Repo grouping
  --scms.[N].is_auto_build
    optional    boolean    body    Indicates whether to automatically build.
  --scms.[N].repo_id
    optional    string    body    Specifies the Repo ID.
  --scms.[N].repo_name
    optional    string    body    Repo name
  --scms.[N].scm_type
    optional    string    body    Repository type, such as Repo or GitHub.
  --scms.[N].source
    optional    string    body    source
  --scms.[N].url
    optional    string    body    Code Repository Address
  --scms.[N].web_url
    optional    string    body    HTTP address of the code repository
  --steps.[N].enable
    optional    boolean    body    Whether to enable this feature.
  --steps.[N].properties.{*}
    optional    object    body    Specific Construction Procedure
  --steps.[N].version
    optional    string    body    Build version
  --timeout.limit
    optional    string    body    Timeout value
  --timeout.unit
    optional    string    body    Timeout time unit
  --triggers.[N].name
    optional    string    body    Trigger type
  --triggers.[N].parameters.[N].name
    optional    string    body    Parameter Name
  --triggers.[N].parameters.[N].value
    optional    string    body    Parameter Value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild CreateBuildJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild CreateBuildJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arch": "x86-64",
    "auto_update_sub_module": false,
    "build_config_type": "ACTION",
    "build_if_code_updated": false,
    "flavor": "2u8g",
    "group_id": "61cd2b1179a74c54853ca1da822dfe21",
    "host_type": "devcloud",
    "job_name": "jobname",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": [
              {
                "disable": "string",
                "display_name": "string",
                "name": "string"
              }
            ],
            "name": "name",
            "value": "codeBranch"
          }
        ]
      }
    ],
    "project_id": "a287e712be6c404ca26e5f69040fa12b",
    "scms": [
      {
        "branch": "master",
        "build_type": "branch",
        "depth": 1,
        "enable_git_lfs": true,
        "end_point_id": "endpointId",
        "group_name": "wukong",
        "is_auto_build": true,
        "repo_id": 2131746215,
        "repo_name": "wukong",
        "scm_type": "codehub",
        "source": "source",
        "url": "git@codehub.git",
        "web_url": "https://codehub.devcloud/xxx"
      }
    ],
    "steps": [
      {
        "enable": true,
        "module_id": "devcloud2018.codeci_action_20043.action",
        "name": "Maven",
        "properties": {
          "{*}": "value"
        },
        "version": 20231001.6
      }
    ],
    "timeout": {
      "limit": 4,
      "unit": "hour"
    },
    "triggers": [
      {
        "name": "hudson.triggers.TimerTrigger",
        "parameters": [
          {
            "name": "codeBranch",
            "value": "master"
          }
        ]
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild CreateBuildJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.job_id
    string    Build task ID.
  status
    string    Status Information
  error
    string    Error Message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "job_id": "db8467d972cc47f7a1bd2a3a3e77596a"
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

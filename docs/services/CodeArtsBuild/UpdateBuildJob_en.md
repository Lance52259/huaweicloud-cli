# UpdateBuildJob

Updating the build task

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v3/jobs/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --arch
    required    string    body    Architecture Using Machines
  --job_id
    required    string    body    Build task ID.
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
  --flavor
    optional    string    body    Executor Specifications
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
  --scms.[N].end_point_id
    optional    string    body    endpointId
  --scms.[N].is_auto_build
    optional    boolean    body    Indicates whether to automatically build.
  --scms.[N].repo_id
    optional    string    body    Specifies the Repo ID.
  --scms.[N].scm_type
    optional    string    body    Repository type, such as Repo or GitHub.
  --scms.[N].source
    optional    string    body    source
  --scms.[N].url
    optional    string    body    Code Repository Address
  --scms.[N].web_url
    optional    string    body    HTTP address of the code repository
  --steps.[N].enable
    optional    boolean    body    Enable
  --steps.[N].properties.{*}
    optional    object    body    Specific Construction Procedure
  --steps.[N].version
    optional    string    body    Build version
```

## Examples

1. Run `hcloud CodeArtsBuild UpdateBuildJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild UpdateBuildJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "arch": "value",
    "auto_update_sub_module": "value",
    "build_config_type": "value",
    "flavor": "value",
    "host_type": "value",
    "job_id": "value",
    "job_name": "value",
    "parameters": [
      {
        "name": "value",
        "params": [
          {
            "limits": [
              {
                "disable": "value",
                "display_name": "value",
                "name": "value"
              }
            ],
            "name": "value",
            "value": "value"
          }
        ]
      }
    ],
    "project_id": "value",
    "scms": [
      {
        "branch": "value",
        "build_type": "value",
        "depth": "value",
        "end_point_id": "value",
        "is_auto_build": true,
        "repo_id": "value",
        "scm_type": "value",
        "source": "value",
        "url": "value",
        "web_url": "value"
      }
    ],
    "steps": [
      {
        "enable": true,
        "module_id": "value",
        "name": "value",
        "properties": {
          "{*}": "value"
        },
        "version": "value"
      }
    ]
  }
}
```

```bash
hcloud CodeArtsBuild UpdateBuildJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.job_id
    string    Build task ID.
  status
    string    Status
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

# DeployFactoryPackages

This API is used to release task packages.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/release-packages/deploy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    optional    string    header    Workplace ID
  --package_ids.[N]
    required    array<string>    body    package id
  --startup_mode
    optional    integer    body    Do you want to start the job immediately after publishing. The value range is 0 and 1, with a default of 1. 1 is Start the job immediately after successful publication. 0 is Do not start immediately
```

## Examples

1. Run `hcloud DataArtsStudio DeployFactoryPackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio DeployFactoryPackages --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "package_ids": [
      {}
    ],
    "startup_mode": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio DeployFactoryPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  deploy_package_details.[N].asy_subtask_num
    integer    The total number of asynchronous subtasks executed.
  deploy_package_details.[N].asy_task_id
    string    Asynchronous job ID, returned to the front-end polling result
  deploy_package_details.[N].package_id
    integer    Publish Package ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deploy_package_details": [
    "string"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.0810",
  "error_msg": "Task does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

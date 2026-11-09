# DeployFactoryPackages

This API is used to release task packages.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/release-packages/deploy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio DeployFactoryPackages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio DeployFactoryPackages --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "package_ids": [
      {}
    ],
    "startup_mode": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio DeployFactoryPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

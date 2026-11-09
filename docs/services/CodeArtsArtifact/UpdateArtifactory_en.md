# UpdateArtifactory

Edit non-Maven repository information

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `PUT /cloudartifact/v5/artifact/`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --format
    required    string    body    **Definition**
    Package type.
    **Constraints**
    N/A.
    **Range**
    **docker**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, and **generic**.
    **Default value**
    None
  --includes_pattern
    required    string    body    **Definition**
    Include Patterns.
    **Constraints**
    Maximum length: 512 characters.
    **Range**
    N/A.
    **Default value**
    None
  --repo_name
    required    string    body    **Definition**
    Repository name.
    **Constraints**
    String length: 1–20 characters.
    **Range**
    N/A.
    **Default value**
    None
  --repository_ids.[N]
    required    array<string>    body    **Definition**
    Repository ID list. Repository ID. The format is *{region}*_*{domainId}*_*{format}*_*{sequence}*. You can find the repository ID on the general page of your self-hosted repos. It is the string located between the last two slashes (/) in the repository URL.
    **Constraints**
    The **region** and **domainId** in the repository ID must be valid values. The valid values of **format** are **npm**, **go**, **pypi**, **rpm**, **composer**, **maven**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, and **ohpm**. The upper limit of **sequence** varies depending on the package.
    **Range**
    N/A.
    **Default value**
    None
  --allow_anonymous
    optional    boolean    body    **Definition**
    Anonymous access allowed or not.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    N/A.
  --auto_clean_snapshot
    optional    boolean    body    **Definition**
    Auto snapshot cleanup.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  --deployment_policy
    optional    string    body    **Definition**
    Deployment policies.
    **Constraints**
    N/A.
    **Range**
    **allowRedeploy**: Overwriting is allowed.
    **disableRedeploy**: Overwriting is forbidden.
    **readOnly**: read-only.
    **Default value**
    None
  --description
    optional    string    body    **Definition**
    Repository description.
    **Constraints**
    Maximum length: 200 characters.
    **Range**
    N/A.
    **Default value**
    None
  --max_unique_snapshots
    optional    string    body    **Definition**
    Maximum number of different snapshots.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
  --project_id
    optional    string    body    **Definition**
    Project ID, which can be obtained by calling an API or from the console. For details about how to obtain the project ID, see *Obtaining a Project ID (CloudArtifact_api_0015.xml)*.
    **Constraints**
    The value contains 32 characters. Only letters and digits are supported.
    **Range**
    N/A.
    **Default value**
    None
  --snapshot_alive_days
    optional    string    body    **Definition**
    Snapshot storage duration.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact UpdateArtifactory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact UpdateArtifactory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "allow_anonymous": true,
    "auto_clean_snapshot": true,
    "deployment_policy": "string",
    "description": "string",
    "format": "string",
    "includes_pattern": "string",
    "max_unique_snapshots": "string",
    "project_id": "string",
    "repo_name": "string",
    "repository_ids": [
      {}
    ],
    "snapshot_alive_days": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact UpdateArtifactory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Result status
  trace_id
    string    Request id
  result
    object    Returned result of the request. The return value varies according to the API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

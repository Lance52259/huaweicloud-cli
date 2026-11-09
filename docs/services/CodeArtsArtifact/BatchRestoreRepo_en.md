# BatchRestoreRepo

Restore components in the recycle bin in batches

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `PUT /cloudartifact/v5/trashes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].format
    optional    string    body    **Definition**
    Package type.
    **Constraints**
    N/A.
    **Range**
    **maven2**, **docker**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, and **generic**.
    **Default value**
    None
  --[N].id
    optional    string    body    **Definition**
    Repository ID. The format is *{region}*_*{domainId}*_*{format}*_*{sequence}*. You can find the repository ID on the general page of your self-hosted repos. It is the string located between the last two slashes (/) in the repository URL.
    **Constraints**
    The **region** and **domainId** in the repository ID must be valid values. The valid values of **format** are **npm**, **go**, **pypi**, **rpm**, **composer**, **maven**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, and **ohpm**. The upper limit of **sequence** varies depending on the package.
    **Range**
    N/A.
    **Default value**
    None
  --[N].status
    optional    string    body    **Definition**
    Current repository status.
    **Constraints**
    N/A.
    **Range**
    **active**: Normal.
    **trash**: Deprecated.
    **delete**: Deleted.
    **Default value**
    None
  --[N].uri
    optional    string    body    **Definition**
    Repository path to be restored.
    **Constraints**
    N/A.
    **Range**
    N/A.
    **Default value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact BatchRestoreRepo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact BatchRestoreRepo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "format": "rpm",
    "id": "xx-xxxxx-x_5a775fdcb14f4431b6c0015618140bc3_rpm_2",
    "status": "active",
    "uri": "xx-xxxxx-x_5a775fdcb14f4431b6c0015618140bc3_rpm_2/1/2"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact BatchRestoreRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.successNum
    integer    **Definition**
    Number of successful items.
    **Range**
    N/A.
  result.failedNum
    integer    **Definition**
    Number of failed items.
    **Range**
    N/A.
  result.failedMessages.[N]
    array<string>    **Definition**
    The failure cause.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "failedMessages": [
      "string"
    ],
    "failedNum": 0,
    "successNum": 0
  },
  "status": "success",
  "trace_id": "string"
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

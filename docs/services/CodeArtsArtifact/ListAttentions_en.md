# ListAttentions

Query the following list

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/attention/artifacts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page_no
    optional    integer    query    Page number.
  --page_size
    optional    integer    query    Page size
  --project_id
    optional    string    query    Project id
```

## Examples

```bash
hcloud CodeArtsArtifact ListAttentions --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  result.totalRecords
    integer    **Definition**
    Total number of records.
    **Range**
    N/A.
  result.totalPages
    integer    **Definition**
    Total number of pages.
    **Range**
    N/A.
  result.data.[N].id
    string    **Definition**
    Sequence number.
    **Range**
    N/A.
  result.data.[N].domainId
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.data.[N].repositoryId
    string    **Definition**
    Repository ID.
    **Range**
    N/A.
  result.data.[N].repositoryName
    string    **Definition**
    Repository name.
    **Range**
    N/A.
  result.data.[N].format
    string    **Definition**
    Package type.
    **Range**
    **maven2**, **docker**, **npm**, **go**, **pypi**, **rpm**, **composer**, **debian**, **conan**, **nuget**, **docker2**, **cocoapods**, **ohpm**, and **generic**.
  result.data.[N].policy
    string    **Definition**
    Repository policies.
    **Range**
    **release** and **snapshot**
  result.data.[N].artifactId
    string    **Definition**
    Sequence number of the component to be favorited.
    **Range**
    N/A.
  result.data.[N].path
    string    **Definition**
    Path of the component to be favorited.
    **Range**
    N/A.
  result.data.[N].modifiedUserName
    string    **Definition**
    Modifier name.
    **Range**
    N/A.
  result.data.[N].modifiedUserId
    string    **Definition**
    Modifier ID.
    **Range**
    N/A.
  result.data.[N].userId
    string    **Definition**
    User ID.
    **Range**
    N/A.
  result.data.[N].modifiedTime
    string    **Definition**
    Modification time, in *yyyy-MM-dd HH:mm:ss* format.
    **Range**
    N/A.
  result.data.[N].region
    string    **Definition**
    Area.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "data": [
      {
        "artifactId": "string",
        "domainId": "string",
        "format": "string",
        "id": "string",
        "modifiedTime": "string",
        "modifiedUserId": "string",
        "modifiedUserName": "string",
        "path": "string",
        "policy": "string",
        "region": "string",
        "repositoryId": "string",
        "repositoryName": "string",
        "userId": "string"
      }
    ],
    "totalPages": 0,
    "totalRecords": 0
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

# ShowInstanceRepository

Get Artifact Repository Details

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace Name
  --repository_name
    required    string    path    Repository Name
```

## Examples

```bash
hcloud SWR ShowInstanceRepository --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --repository_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    Repository ID
  name
    string    Repository name
  namespace_name
    string    Namespace name
  namespace_id
    integer    Namespace ID
  tag_count
    integer    Number of artifact versions in the repository
  pull_count
    integer    Total number of downloads
  artifact_count
    integer    Total number of artifact packages
  description
    string    Description
  created_at
    string    Creation time
  updated_at
    string    Update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifact_count": 12,
  "created_time": "2020-09-19T01:39:58.326Z",
  "description": "test",
  "id": 158,
  "name": "test",
  "namespace_id": 36,
  "namespace_name": "ccccc",
  "pull_count": 12,
  "tag_count": 1,
  "updated_time": "2020-10-27T07:28:04.051Z"
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

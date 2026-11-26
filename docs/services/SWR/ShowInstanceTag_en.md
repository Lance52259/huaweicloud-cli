# ShowInstanceTag

Obtain the tag information of an artifact

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/tags/{{tag_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instance_id
    required    string    path    Enterprise repository instance ID
  --namespace_name
    required    string    path    Namespace name
  --repository_name
    required    string    path    Repository name
  --tag_name
    required    string    path    Tag name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ShowInstanceTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ShowInstanceTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "repository_name": "value",
    "tag_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ShowInstanceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Version name
  artifact_id
    integer    Associated artifact ID
  digest
    string    Associated artifact digest
  id
    integer    Version ID
  repository_id
    integer    Artifact repository ID
  type
    string    Artifact type, e.g., IMAGE
  namespace_id
    integer    Namespace ID
  media_type
    string    Artifact MIME type
  manifest_media_type
    string    Artifact metadata MIME type
  pull_time
    string    Last pull time
  push_time
    string    Last push time
  size
    integer    Artifact size, unit: Byte
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifact_id": 1978,
  "digest": "sha256:3ee2a6bffb6dfec67be23fd0f6c0e8a48620277582e01800b4ad3c03ad0d9489",
  "id": 3804,
  "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
  "media_type": "application/vnd.docker.container.image.v1+json",
  "name": "latest",
  "namespace_id": 87,
  "pull_time": "0001-01-01T00:00:00.000Z",
  "push_time": "2021-02-03T10:22:11.840Z",
  "repository_id": 402,
  "size": 8049952,
  "type": "IMAGE"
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

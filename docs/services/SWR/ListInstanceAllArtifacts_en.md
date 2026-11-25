# ListInstanceAllArtifacts

Get a list of all artifact versions in a repository instance (This interface is supported only in enterprise repository instances with version 25.6.0 or later)

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/artifacts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The marker and limit parameters must be used together.**
  --marker
    optional    integer    query    Query marker when performing a paginated query. Use the next_marker value returned by the previous API call. The default value is 1. **Note: The marker and limit parameters must be used together.**
```

## Examples

```bash
hcloud SWR ListInstanceAllArtifacts --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  artifacts.[N].digest
    string    Artifact digest
  artifacts.[N].id
    integer    Artifact ID
  artifacts.[N].repository_id
    integer    Repository ID
  artifacts.[N].repository_name
    string    Repository name
  artifacts.[N].type
    string    Artifact type
  artifacts.[N].namespace_id
    integer    Namespace ID
  artifacts.[N].media_type
    string    Artifact MIME type
  artifacts.[N].manifest_media_type
    string    Artifact metadata MIME type
  artifacts.[N].pull_time
    string    Last pull time
  artifacts.[N].push_time
    string    Last push time
  artifacts.[N].size
    integer    Artifact size, unit: Byte
  artifacts.[N].tags.[N].id
    integer    Tag ID
  artifacts.[N].tags.[N].repository_id
    integer    Artifact repository ID
  artifacts.[N].tags.[N].artifact_id
    integer    Artifact version ID
  artifacts.[N].tags.[N].name
    string    Tag name
  artifacts.[N].tags.[N].push_time
    string    Tag push time
  artifacts.[N].tags.[N].pull_time
    string    Tag pull time
  artifacts.[N].extra_attrs.{*}
    object    Additional attributes of the artifact, such as the build time (created), supported operating system (os), and supported CPU architecture (architecture).
  artifacts.[N].references.[N].parent_id
    integer    ID of the parent artifact.
  artifacts.[N].references.[N].child_id
    integer    ID of the child artifact.
  artifacts.[N].references.[N].child_digest
    string    Digest of the child artifact.
  artifacts.[N].references.[N].platform.architecture
    string    CPU architecture applicable to the artifact.
  artifacts.[N].references.[N].platform.os
    string    Operating system applicable to the artifact.
  artifacts.[N].references.[N].platform.os.version
    string    Operating system version applicable to the artifact.
  artifacts.[N].references.[N].platform.os.features.[N]
    array<string>    Operating system features applicable to the artifact.
  artifacts.[N].references.[N].platform.variant
    string    A variant within the same CPU series. For example, Intel i5-13400 and i5-13600 are different variants of the same generation.
  next_marker
    integer    The starting ID for the next pagination query. If this value is not returned, it means that the data has been fully queried.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifacts": [
    {
      "digest": "sha256:3ee2a6bffb6dfec67be23fd0f6c0e8a48620277582e01800b4ad3c03ad0d9489",
      "id": 3804,
      "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
      "media_type": "application/vnd.docker.container.image.v1+json",
      "namespace_id": 87,
      "pull_time": "0001-01-01T00:00:00.000Z",
      "push_time": "2021-02-03T10:22:11.840Z",
      "repository_id": 402,
      "size": 8049952,
      "type": "IMAGE"
    }
  ],
  "next_marker": 10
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

# ListInstanceArtifacts

Get artifact list

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise repository instance ID
  --namespace_name
    required    string    path    Namespace name
  --repository_name
    required    string    path    Repository name
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --tags
    optional    string    query    Artifact version to include, fuzzy matching condition
  --type
    optional    string    query    Artifact type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceArtifacts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceArtifacts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "repository_name": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "tags": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceArtifacts --cli-profile=profileName --cli-jsonInput=request.json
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
  total
    integer    Total number of artifacts
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifacts": [
    {
      "digest": "sha256:88c944609af7a85c8c2a822a5fc50702570d126f9883c0831f5122849f5cebf4",
      "id": 242,
      "manifest_media_type": "application/vnd.docker.distribution.manifest.v2+json",
      "media_type": "application/vnd.docker.container.image.v1+json",
      "namespace_id": 7,
      "pull_time": "2025-08-27T12:30:01.396Z",
      "push_time": "2025-07-23T08:27:47.327Z",
      "repository_id": 37,
      "repository_name": "hwofficial/vault",
      "size": 38937129,
      "tags": [
        {
          "artifact_id": 242,
          "id": 294,
          "name": "1.0.3",
          "pull_time": "2025-08-19T09:29:05.492Z",
          "push_time": "2025-07-23T08:27:47.489Z",
          "repository_id": 37
        }
      ],
      "type": "IMAGE"
    }
  ],
  "total": 1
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

# ShowInstanceArtifactAddition

Get artifact additional information

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/additions/{{addition}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --addition
    required    string    path    Artifact additional information
  --instance_id
    required    string    path    Enterprise repository instance ID
  --namespace_name
    required    string    path    Namespace name
  --reference
    required    string    path    Artifact digest
  --repository_name
    required    string    path    Repository name
```

## Examples

1. Run `hcloud SWR ShowInstanceArtifactAddition --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ShowInstanceArtifactAddition --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "addition": "value",
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  }
}
```

```bash
hcloud SWR ShowInstanceArtifactAddition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  build_histories.[N].created_at
    string    Build time
  build_histories.[N].created_by
    string    Build command
  build_histories.[N].empty_layer
    boolean    Whether it is an empty layer
  build_histories.[N].mediaType
    string    Layer format
  build_histories.[N].size
    integer    Layer size
  build_histories.[N].digest
    string    Layer SHA256 information
  total
    integer    Total number of build histories
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_histories": [
    {
      "created_by": "/bin/sh -c #(nop) ADD file:aa56bc8f2fea9c0c81ca085bfa273ad1a3b0d46f51b8c9c61b483340c902024f in / ",
      "digest": "sha256:a5b4cfae24aaa36d4b7f3c9ee3b096c91dbc0a9290b383f5146225f8a5ee0b83",
      "empty_layer": false,
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 699243
    }
  ],
  "total": 2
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

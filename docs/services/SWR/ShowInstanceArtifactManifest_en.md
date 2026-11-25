# ShowInstanceArtifactManifest

Obtain the manifest information of an artifact

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/manifest`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Registry instance ID
  --namespace_name
    required    string    path    Namespace name
  --reference
    required    string    path    Artifact digest
  --repository_name
    required    string    path    Artifact repository name. If repository_name in your image name contains /, replace / with %2F before sending the request. Note: When using the curl command to send a request, replace / with %252F (that is, % in %2F is encoded as %25) and send the request again.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ShowInstanceArtifactManifest --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ShowInstanceArtifactManifest --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value",
    "reference": "value",
    "repository_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ShowInstanceArtifactManifest --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "digest": "sha256:172acc6b1fe2930754a9f9d94703a7d571a1eb38cf54f93f47a5a47383baab20",
    "mediaType": "application/vnd.docker.container.image.v1+json",
    "size": 1216
  },
  "layers": [
    {
      "digest": "sha256:da9a91b252b0ddcdb64ac42b23b8c1ae6ef3f020987988ebc882d9ec98144df0",
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 96
    }
  ],
  "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
  "schemaVersion": 2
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

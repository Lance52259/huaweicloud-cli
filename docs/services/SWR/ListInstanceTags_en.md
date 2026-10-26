# ListInstanceTags

Get repository tags

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/tags`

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
  --is_accessory
    optional    boolean    query    Whether to return artifact accessories, default is true
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "repository_name": "value"
  },
  "query": {
    "is_accessory": true,
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].name
    string    Version name
  tags.[N].artifact_id
    integer    Associated artifact ID
  tags.[N].digest
    string    Associated artifact digest
  tags.[N].id
    integer    Version ID
  tags.[N].repository_id
    integer    Artifact repository ID
  tags.[N].type
    string    Artifact type, e.g., IMAGE
  tags.[N].namespace_id
    integer    Namespace ID
  tags.[N].media_type
    string    Artifact MIME type
  tags.[N].manifest_media_type
    string    Artifact metadata MIME type
  tags.[N].pull_time
    string    Last pull time
  tags.[N].push_time
    string    Last push time
  tags.[N].size
    integer    Artifact size, unit: Byte
  total
    integer    Total number of artifacts
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "tags": [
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
    ],
    "total": 1
  }
]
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

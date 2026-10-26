# ListInstanceAccessories

Get artifact accessories list

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}/artifacts/{{reference}}/accessories`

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
  --reference
    required    string    path    Artifact digest
  --repository_name
    required    string    path    Artifact name
  --limit
    optional    integer    query    Number of items to return, default is 10, maximum is 100. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: The offset and limit parameters must be used together, and offset must be 0 or a multiple of limit.**
  --type
    optional    string    query    Accessory type, signature.cosign
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceAccessories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceAccessories --skeleton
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
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceAccessories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  accessories.[N].id
    integer    Accessory ID
  accessories.[N].artifact_id
    integer    Accessory artifact ID
  accessories.[N].subject_artifact_id
    integer    artifact ID of Accessory
  accessories.[N].size
    integer    Accessory size
  accessories.[N].digest
    string    Accessory SHA256 value
  accessories.[N].type
    string    Accessory type
  accessories.[N].created_at
    string    Accessory creation time
  total
    integer    Total number of artifact accessories
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accessories": [
    {
      "artifact_id": 1545,
      "created_at": "2022-11-12T01:23:53.522Z",
      "digest": "sha256:41e7031f751aa3b8eaeaa94cf73af943a77bc50f26bb36043c710253a6345a8a",
      "id": 2,
      "size": 558,
      "subject_artifact_id": 448,
      "type": "signature.cosign"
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

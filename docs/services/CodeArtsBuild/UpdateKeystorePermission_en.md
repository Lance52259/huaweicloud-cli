# UpdateKeystorePermission

This API is used to configure permissions for a file.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v2/keystore/permission/edit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --delete
    required    boolean    body    delete
  --id
    required    string    body    id
  --keystore_id
    required    string    body    keystore_id
  --modify
    required    boolean    body    modify
  --usage
    required    boolean    body    usage
  --user_name
    required    string    body    user_name
  --can_absent
    optional    boolean    body    can_absent
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild UpdateKeystorePermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild UpdateKeystorePermission --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "can_absent": true,
    "delete": false,
    "id": "6906c7d43aa711efb818fa163ed0d7fd",
    "keystore_id": "b1bed54ba70644c0a9b2b742eb060abe",
    "modify": true,
    "usage": false,
    "user_name": "codeci_participant"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild UpdateKeystorePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result
    string    Result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": "408280cf7a1f11efb818fa163ed0d7fd",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

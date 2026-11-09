# AddKeystorePermission

This API is used to grant a user the permissions for a file.

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `POST /v2/keystore/permission/add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --can_absent
    required    boolean    body    Whether editable
  --delete
    required    boolean    body    Whether granted the delete permission.
  --keystore_id
    required    string    body    File key ID.
  --modify
    required    boolean    body    Whether granted the modification permission.
  --setting
    required    boolean    body    Is there any setting permission
  --usage
    required    boolean    body    Whether granted the use permission.
  --user_id
    required    string    body    userID
  --user_name
    required    string    body    Username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsBuild AddKeystorePermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsBuild AddKeystorePermission --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "can_absent": true,
    "delete": false,
    "keystore_id": "b1bed54ba70644c0a9b2b742eb060abe",
    "modify": true,
    "setting": true,
    "usage": false,
    "user_id": "acff697b7d424422a6f5d40453655678",
    "user_name": "codeci_participantcodeci_participant"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsBuild AddKeystorePermission --cli-profile=profileName --cli-jsonInput=request.json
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

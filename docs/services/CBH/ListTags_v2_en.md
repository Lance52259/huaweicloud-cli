# ListTags

This API is used to query the resource tags of an account in a project.

- Service: CBH (CBH)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cbs/instance/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBH ListTags/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Tag key.
    
    > Note:
    - A key can contain 1 to 128 characters.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters: _. : = + - @
    - Do not enter labels starting with **_sys_**, which are system labels.
    - Recommended regular expression: ^((?!_sys_)[\\p{L}\\p{Z}\\p{N}_.:=+\\-@]*)$
  tags.[N].values.[N]
    array<string>    List of tag values.
    
    > Note:
    - A value can contain 0 to 255 characters.
    - Can contain UTF-8 letters, digits, spaces, and the following characters: _. : / = + - @ Recommended regular expression: ^([\p{L}\p{Z}\p{N}_.:\/=+\-@]*)$
    - The value can be empty or null.
    - The value of a predefined tag cannot be empty or null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "cbh-test",
      "values": [
        "test1",
        "test2"
      ]
    },
    {
      "key": "cbh-test1",
      "values": [
        "test3",
        "test4"
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "description": "Incorrect request parameters.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "Not CBH instances found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

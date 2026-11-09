# UpdateJobResourceOwner

This API is used to change the owner of a program package.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v2.0/{{project_id}}/resources/owner`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_name
    required    string    body    The group name, which contains a maximum of 64 characters. Only digits, letters, periods (.), underscores (_), and hyphens (-) are allowed.
  --new_owner
    required    string    body    The name of the new owner, which contains 5 to 32 characters, including only digits, letters, underscores (_), and hyphens (-). It cannot start with a digit.
  --resource_name
    optional    string    body    The package name (including the file name extension), which contains a maximum of 128 characters.
```

## Examples

```bash
hcloud DLI UpdateJobResourceOwner --cli-profile=profileName --project_id=value --group_name=value --new_owner=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0002",
  "error_msg": "No such user. userName: ss."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

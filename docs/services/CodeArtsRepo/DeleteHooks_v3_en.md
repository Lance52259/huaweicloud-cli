# DeleteHooks

Code submission automatically triggers compilation and building, and the repository hook is deleted.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `DELETE /v1/repositories/{{group_name}}/{{repository_name}}/hooks/{{hook_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_name
    required    string    path    Group Name (Example: git@codehub.alpha.devcloud.inhuawei.com:Demo00228/testword.git Group Name: Demo00228)
  --hook_id
    required    integer    path    Deletes the hook of a specified repository by ID.
  --repository_name
    required    string    path    Repository name
```

## Examples

```bash
hcloud CodeArtsRepo DeleteHooks/v3 --cli-profile=profileName --group_name=value --hook_id=1 --repository_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result
    object    Result
  status
    string    Response Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

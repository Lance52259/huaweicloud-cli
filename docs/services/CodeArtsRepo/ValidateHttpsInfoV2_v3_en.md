# ValidateHttpsInfoV2

Invoke the GitLab interface to check whether the user name and password entered when the user uploads or downloads code using HTTPS are valid.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/user/{{iam_user_uuid}}/validate-https-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --iam_user_uuid
    required    string    path    User iam_user_uuid
  --pwd
    required    string    body    HTTPS password
```

## Examples

```bash
hcloud CodeArtsRepo ValidateHttpsInfoV2/v3 --cli-profile=profileName --iam_user_uuid=value --pwd=value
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
    string    Result
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "verificationPassed",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

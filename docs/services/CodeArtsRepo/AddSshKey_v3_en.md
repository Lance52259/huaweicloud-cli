# AddSshKey

Adding an SSH Key

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v1/users/sshkey`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --key
    required    string    body    Key
  --title
    required    string    body    Name
```

## Examples

```bash
hcloud CodeArtsRepo AddSshKey/v3 --cli-profile=profileName --key=value --title=value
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
  result.id
    string    Key ID
  result.key
    string    Key
  result.title
    string    Name
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "id": "1034531",
    "key": "ssh-rsa AAAAB3NzaC1yc2XXXXXxxXXX",
    "title": "z00464114@SZXG4Z004641141"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

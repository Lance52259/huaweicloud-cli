# AddDeployKeyV2

Adding a Deployment Key

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/repositories/{{repository_id}}/deploy-keys`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --repository_id
    required    integer    path    Warehouse Primary Key ID
  --application
    required    string    body    Source of the SSH Key Used for Deployment
  --can_push
    required    boolean    body    Can the SSH Key Used for Deployment Push Code?
  --key
    required    string    body    SSH key used for deployment
  --key_title
    required    string    body    Name of the SSH key used for deployment
```

## Examples

1. Run `hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "application": "value",
    "can_push": true,
    "key": "value",
    "key_title": "value"
  },
  "path": {
    "repository_id": 1
  }
}
```

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  result.can_push
    boolean    Whether to allow push
  result.created_at
    string    Deployment Key Creation Time
  result.key
    string    Deploy Keys
  result.key_id
    string    Deployment Key ID
  result.key_title
    string    Deployment Key Name
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAxxxxxxxxxxxxx",
    "key_id": "1034546",
    "key_title": "z00464114@SZXG4Z004641141"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

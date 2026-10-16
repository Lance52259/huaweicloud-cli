# ResetAccountPassword

reset account password.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/account-mgmt/accounts/password/reset`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instance_type
    required    string    body    instance type
  --resource_provider
    required    string    body    resource provider
  --resource_type
    required    string    body    resource type
  --resources_id.[N]
    required    array<string>    body    resources id
  --vendor
    required    string    body    vendor
  --accounts_password_change_status.[N]
    optional    array<string>    body    The status of accounts that need password change, enumeration values
    
    TO_BE_CHANGED：Password change pending
    FAILED：Password change failed
    SUCCESSFUL：Password change successful
    PROCESSING：Password change in progress
    
    If not passed, default to modifying all status accounts
```

## Examples

1. Run `hcloud COC ResetAccountPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ResetAccountPassword --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accounts_password_change_status": [
      {}
    ],
    "instance_type": "value",
    "resource_provider": "value",
    "resource_type": "value",
    "resources_id": [
      {}
    ],
    "vendor": "value"
  }
}
```

```bash
hcloud COC ResetAccountPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    provider code
  error_code
    string    Request response code, the value ranges from 0000 to 9999. In normal cases, the value is 0
  error_msg
    string    Request response description
  data
    string    Response data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "success",
  "error_code": 0,
  "error_msg": "",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

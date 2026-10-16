# CreatePasswordChangePlan

create password change plan.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/account-mgmt/accounts/password-change-plan`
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
  --accounts_not_to_be_changed.[N]
    optional    array<string>    body    accounts not to be changed. This field does not take effect when account_to_be_changed is not empty!!! When both are empty, all accounts are modified by default.
  --accounts_password_change_status.[N]
    optional    array<string>    body    The status of accounts that need password change, enumeration values
    
    TO_BE_CHANGED：Password change pending
    FAILED：Password change failed
    SUCCESSFUL：Password change successful
    PROCESSING：Password change in progress
    
    If not passed, default to modifying all status accounts
  --accounts_to_be_changed.[N]
    optional    array<string>    body    accounts to be changed
```

## Examples

1. Run `hcloud COC CreatePasswordChangePlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreatePasswordChangePlan --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accounts_not_to_be_changed": [
      {}
    ],
    "accounts_password_change_status": [
      {}
    ],
    "accounts_to_be_changed": [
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
hcloud COC CreatePasswordChangePlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    Service identification
  error_code
    string    Request response code, range 0000~9999, normal value 0
  error_msg
    string    Request response description
  data.total
    integer    Total number of password change plans
  data.list.[N].plan_id
    string    plan id
  data.list.[N].resource_id
    string    resource id
  data.list.[N].account_name
    string    account name
  data.list.[N].password
    string    password
  data.list.[N].project_id
    string    project id
  data.list.[N].create_time
    integer    create time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "string",
  "error_code": "0",
  "error_msg": "string",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

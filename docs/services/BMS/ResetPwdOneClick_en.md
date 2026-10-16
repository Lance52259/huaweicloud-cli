# ResetPwdOneClick

This API is used to reset the password of the BMS management account (root or Administrator) when one-click password reset is supported.You can use the Querying Whether One-Click Password Reset Is Supported API to check whether one-click password reset is supported.

- Service: BMS (BMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/baremetalservers/{{server_id}}/os-reset-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID. You can obtain the BMS ID from the BMS console or using the Querying BMSs (Native OpenStack API) API.
  --reset-password.new_password
    required    string    body    Specifies the new BMS password. This API does not check password security. Ensure that the password complexity complies with the password rules. The password must comply with the following rules:Consists of 8 to 26 characters.Contains at least three of the following character types:Uppercase letters Lowercase letters Digits Special characters: Windows: !@$%-_=+[]:./? Linux: !@%^-_=+[]{}:,./? Cannot contain the username or the username in reverse. Cannot contain more than two characters in the same sequence as they appear in the username. (This requirement applies only to Windows BMSs.)
```

## Examples

```bash
hcloud BMS ResetPwdOneClick --cli-profile=profileName --project_id=value --server_id=value --reset-password.new_password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

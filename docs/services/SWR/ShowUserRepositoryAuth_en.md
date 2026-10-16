# ShowUserRepositoryAuth

Query image permissions.

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/access`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --namespace
    required    string    path    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  --repository
    required    string    path    Image repository name
```

## Examples

```bash
hcloud SWR ShowUserRepositoryAuth --cli-profile=profileName --namespace=value --repository=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    id
  name
    string    Organization name. Enter 1 to 64 characters, starting with a lowercase letter and ending with a lowercase letter or digit. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. Periods, underscores, and hyphens cannot be placed next to each other. A maximum of two consecutive underscores are allowed.
  self_auth.user_id
    string    User ID, which needs to be obtained from IAM.
  self_auth.user_name
    string    Username, which needs to be obtained from IAM.
  self_auth.auth
    integer    User permission. **7**: Manage. **3**: Write. **1**: Read.
  others_auths.[N].user_id
    string    User ID, which needs to be obtained from IAM.
  others_auths.[N].user_name
    string    Username, which needs to be obtained from IAM.
  others_auths.[N].auth
    integer    User permission. **7**: Manage. **3**: Write. **1**: Read.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": 1422,
  "name": "group",
  "others_auths": [
    {
      "auth": "\u00017\n",
      "user_id": "fb3f175c1fd146ab8cdae3272be6107b",
      "user_name": "liugenping01"
    }
  ],
  "self_auth": {
    "auth": "\u00017\n",
    "user_id": "3059e6b5562241fda3fa441cca6f228b",
    "user_name": "liugenping"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

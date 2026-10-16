# ListUsersForEnterpriseProject



- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    ID of the enterprise project to be queried.
```

## Examples

```bash
hcloud IAM ListUsersForEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].domain_id
    string    ID of the account to which an authorized user belongs.
  users.[N].id
    string    ID of the authorized user.
  users.[N].name
    string    Name of the authorized user.
  users.[N].enabled
    boolean    Indicates whether the authorized user is enabled. The value can be true or false. The default value is true.
  users.[N].description
    string    Description of the authorized user.
  users.[N].policy_num
    integer    Number of policies that have been assigned to the authorized user.
  users.[N].lastest_policy_time
    integer    Time when the user was lately associated with a policy for an enterprise project. Unit: ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "description": "IAMDescriptionA",
      "domain_id": "d78cbac186b744899480f25bd02...",
      "enabled": true,
      "id": "07667db96a00265f1fc0c003a...",
      "lastest_policy_time": 1589874427000,
      "name": "IAMUserA",
      "policy_num": 2
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

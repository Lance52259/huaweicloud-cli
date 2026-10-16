# ShowIamUser

Query Iam User New

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/user-info/iam/user`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    optional    string    body    account name
  --user_ids
    optional    string    body    account ID
```

## Examples

```bash
hcloud DAS ShowIamUser --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    object    IAM user information
  total
    integer    Total number of IAM users
  primary_account_id
    string    account ID
  primary_account_name
    string    account name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {},
  "primary_account_id": "string",
  "primary_account_name": "string",
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

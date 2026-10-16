# ListSubUsers

get sub-users

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/user-info/iam/sub-users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    optional    string    query    Connection ID
  --keywords
    optional    string    query    search keyword
```

## Examples

```bash
hcloud DAS ListSubUsers --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].domain_id
    string    tenant ID
  data.[N].id
    string    user ID
  data.[N].name
    string    username
  total
    integer    Total count
  primary_account_id
    string    account ID
  primary_account_name
    string    account name
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

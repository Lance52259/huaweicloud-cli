# ListUsers

This API is used to query the user list in the system. It is applicable when you need to view all users or filter users based on specific conditions. Administrators or the system can query the user list through this API. The prerequisite is that users already exist and the querier has the required permissions. After the query is complete, the API returns the list of users that meet the criteria. If no users exist or the querier does not have the required permissions, the API returns the corresponding error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/users/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ListUsers --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].userName
    string    **Definition**: Name of the authorized user.
    **Value Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "userName": "app"
    },
    {
      "userName": "zx-test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

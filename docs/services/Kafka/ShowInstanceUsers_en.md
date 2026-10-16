# ShowInstanceUsers

This API is used to query the user list.

User management is supported only when SASL is enabled for the Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud Kafka ShowInstanceUsers --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].user_name
    string    Username.
    
    A username must start with a letter. It can contain 4 to 64 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  users.[N].user_desc
    string    User description.
  users.[N].role
    string    User role.
  users.[N].default_app
    boolean    Whether an application is the default application.
  users.[N].created_time
    integer    Creation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "users": [
    {
      "created_time": 1615431764734,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "xxxa"
    },
    {
      "created_time": 1615364062463,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "test"
    },
    {
      "created_time": 1617194246328,
      "default_app": false,
      "role": "guest",
      "user_desc": "",
      "user_name": "ROOT"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DeleteUser

This API is used to delete a user.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --user_name
    required    string    path    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ DeleteUser --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  message
    string    **Definition**
    Information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "message": "delete user success."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListQueueUsers

This API is used to query names of all users who can use a specified queue.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/queues/{{queue_name}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --queue_name
    required    string    path    Queue name.
```

## Examples

```bash
hcloud DLI ListQueueUsers --cli-profile=profileName --project_id=value --queue_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  privileges
    array    Users who are granted with the permission to use this queue and the permission array to which users belong.
  privileges.is_admin
    boolean    Whether the user is an administrator.
  privileges.privileges
    array    Permission of the user on the database.
  privileges.user_name
    string    Name of the user who has permission on the current database.
  queue_name
    string    Queue name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "message",
  "privileges": [
    {
      "is_admin": true,
      "privileges": [
        "string"
      ],
      "user_name": "string"
    }
  ],
  "queue_name": "queue1"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

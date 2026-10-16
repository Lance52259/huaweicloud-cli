# RegisterAuthorizedQueue

This API is used to share a specific queue with other users. You can grant users with the permission to use the specified queue or revoke the permission.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/queues/user-authorization`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Permission granting or revocation action. The value can be grant, revoke, or update. A user can perform the update operation only when the user has both the grant and revoke permissions. grant: Indicates to grant users with permissions. revoke: Indicates to revoke permissions. update: Indicates to clear all the original permissions and assign the permissions in the provided permission array.
  --privileges.[N]
    required    array<string>    body    List of permissions to be granted, revoked, or updated. The following permissions are supported: 
     SUBMIT_JOB: Submit a job. 
     CANCEL_JOB: Cancel a job. 
     DROP_QUEUE: Delete a queue. 
     Note: 
    If the update list is empty, all permissions of the queue granted to the user are revoked.
  --queue_name
    required    string    body    Queue name.
  --user_name
    required    string    body    Name of the authorized user. The username is used when the queue usage permission is granted to the user, revoked, or updated.
```

## Examples

1. Run `hcloud DLI RegisterAuthorizedQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI RegisterAuthorizedQueue --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "privileges": [
      {}
    ],
    "queue_name": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RegisterAuthorizedQueue --cli-profile=profileName --cli-jsonInput=request.json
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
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

# ShowUser

This API is used to query user details.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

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
hcloud RocketMQ ShowUser --cli-profile=profileName --project_id=value --instance_id=value --user_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_key
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  secret_key
    string    **Definition**
    Key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  white_remote_address
    string    **Definition**
    IP address whitelist.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  admin
    boolean    **Definition**
    Whether the user is an administrator.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  default_topic_perm
    string    **Definition**
    Default topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  default_group_perm
    string    **Definition**
    Default consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permission.
    - **DENY**: no permission.
    **Default Value**
    N/A
  topic_perms.[N].name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topic_perms.[N].perm
    string    **Definition**
    Topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  group_perms.[N].name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  group_perms.[N].perm
    string    **Definition**
    Consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permission.
    - **DENY**: no permission.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key": "test_01",
  "admin": false,
  "default_group_perm": "DENY",
  "default_topic_perm": "SUB",
  "group_perms": [],
  "secret_key": "Abcd1234!",
  "topic_perms": [],
  "white_remote_address": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

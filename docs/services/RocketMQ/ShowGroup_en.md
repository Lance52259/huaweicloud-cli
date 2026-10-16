# ShowGroup

This API is used to query details about a specified consumer group.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group
    required    string    path    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowGroup --cli-profile=profileName --project_id=value --group=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enabled
    boolean    **Definition**
    Whether consumption is allowed.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  broadcast
    boolean    **Definition**
    Whether to enable broadcast.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  brokers.[N]
    array<string>    **Definition**
    List of associated brokers.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  group_desc
    string    **Definition**
    Consumer group description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  created_at
    integer    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  retry_max_time
    integer    **Definition**
    Maximum number of retries.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  permissions.[N]
    array<string>    **Definition**
    Permission.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  consume_orderly
    boolean    **Definition**
    Whether to enable orderly consumption.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  group_online
    boolean    **Definition**
    Whether a consumer group is online.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "broadcast": true,
  "brokers": [
    "broker-0"
  ],
  "consume_orderly": false,
  "created_at": 1768549443385,
  "enabled": true,
  "group_desc": "group_description",
  "group_online": false,
  "name": "test",
  "permissions": [],
  "retry_max_time": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowTopicAccessPolicy

This API is used to query user permissions.

User management is supported only when SASL is enabled for the Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/topics/{{topic_name}}/accesspolicy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic_name
    required    string    path    Topic name.
```

## Examples

```bash
hcloud Kafka ShowTopicAccessPolicy --cli-profile=profileName --project_id=value --instance_id=value --topic_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Topic name.
  topic_type
    integer    **Definition**
    Topic type.
    **Range**
    - **0**: common topic
    - **1**: system (internal) topic
  policies.[N].owner
    boolean    Whether a user is the one selected during topic creation.
  policies.[N].user_name
    string    Username.
  policies.[N].access_policy
    string    Permission type.
    - **all**: subscribe and publish permissions.
    - **pub**: publish permissions.
    - **sub**: subscribe permissions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "topic-test",
  "policies": [
    {
      "access_policy": "pub",
      "owner": false,
      "user_name": "xxxa"
    },
    {
      "access_policy": "all",
      "owner": false,
      "user_name": "root"
    }
  ],
  "topic_type": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

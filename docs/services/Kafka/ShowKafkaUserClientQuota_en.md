# ShowKafkaUserClientQuota

This API is used to query quotas of a Kafka instance. A list of quotas is returned if the query succeeds.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-user-client-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

```bash
hcloud Kafka ShowKafkaUserClientQuota --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.[N].user
    string    Username.
    
    Either the username or the client ID must be specified if the quotas are not applied to all users or clients.
  quotas.[N].client
    string    Client ID.
    
    Either the username or the client ID must be specified if the quotas are not applied to all users or clients.
  quotas.[N].user-default
    boolean    Whether to use the default user settings.
      - Yes: Apply the quota to all users. In this case, the username cannot be set.
      - No: Apply the quota to specific users. In this case, set the username.
  quotas.[N].client-default
    boolean    Whether to use the default client settings.
      - Yes: Apply the quota to all clients. In this case, the client ID cannot be set.
      - No: Apply the quota to specific clients. In this case, set the client ID.
  quotas.[N].producer-byte-rate
    integer    Production rate limit. The unit is byte/s.
  quotas.[N].consumer-byte-rate
    integer    Consumption rate limit. The unit is byte/s.
    
    > Either the production rate limit or the consumption rate limit must be specified.
  count
    integer    Number of user or client quotas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "quotas": [
    {
      "client": null,
      "client-default": true,
      "consumer-byte-rate": 2097152,
      "producer-byte-rate": 2097152,
      "user": "test",
      "user-default": false
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowShrinkCheckResult

This API is used for pre-check before decreasing instance specifications.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{engine}}/{{project_id}}/instances/{{instance_id}}/shrink-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    required    string    path    Message engine.
  --instance_id
    required    string    path    Instance ID.
  --new_broker_num
    optional    string    body    Number of brokers after the decrease.
```

## Examples

```bash
hcloud Kafka ShowShrinkCheckResult --cli-profile=profileName --project_id=value --engine=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether the pre-check succeeds.
  check_detail.[N].broker_id
    integer    Broker ID.
  check_detail.[N].can_delete
    boolean    Whether the broker can be deleted.
  check_detail.[N].is_zk_node
    boolean    Whether the broker is registered on ZooKeeper.
  check_detail.[N].is_controller
    boolean    Whether the broker is a controller.
  check_detail.[N].has_topics
    boolean    Whether a broker has topics.
  check_detail.[N].topics.[N]
    array<string>    Topic name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_detail": [
    {
      "broker_id": 4,
      "can_delete": false,
      "has_topics": true,
      "is_controller": false,
      "is_zk_node": false,
      "topics": [
        "test"
      ]
    }
  ],
  "success": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

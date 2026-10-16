# ModifyKafkaTopicQuota

This API is used to submit a topic-level quota modification task to a Kafka instance. If the task is successfully submitted, a job ID of the quota task is returned.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `PUT /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-topic-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --consumer_byte_rate
    optional    integer    body    Consumer rate.
  --producer_byte_rate
    optional    integer    body    Producer rate.
  --topic
    optional    string    body    Topic name.
```

## Examples

1. Run `hcloud Kafka ModifyKafkaTopicQuota --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ModifyKafkaTopicQuota --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "consumer_byte_rate": 1,
    "producer_byte_rate": 1,
    "topic": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Kafka ModifyKafkaTopicQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of a quota configuration task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "ff8080828bdc0f64018bdcadfd8f00d7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

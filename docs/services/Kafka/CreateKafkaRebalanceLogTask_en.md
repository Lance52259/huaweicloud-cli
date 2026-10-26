# CreateKafkaRebalanceLogTask

This API is used to enable Kafka instance rebalancing logging.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/log/rebalance-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud Kafka CreateKafkaRebalanceLogTask --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8a2c259182ab0e9d0182ab1882560009"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

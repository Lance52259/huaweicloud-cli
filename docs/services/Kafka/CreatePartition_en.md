# CreatePartition

This API is used to add partitions to a topic for a Kafka instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/management/topics/{{topic}}/partitions-reassignment`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --topic
    required    string    path    Topic name.
  --partition
    optional    integer    body    Total number of partitions after the addition. The value must be larger than current number of partitions. Maximum value: **200**.
```

## Examples

```bash
hcloud Kafka CreatePartition --cli-profile=profileName --project_id=value --instance_id=value --topic=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

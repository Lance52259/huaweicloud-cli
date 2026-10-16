# ShowKafkaLogTask

This API is used to query a log task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/kafka/instances/{{instance_id}}/logs/{{log_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID You can call the API for querying all instances to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --log_type
    required    string    path    **Definition**
    Log task type.
    **Constraints**
    N/A
    **Range**
    - **REBALANCE**: rebalancing logs
    - **topic_log**: topic logs
    **Default Value**
    N/A
```

## Examples

```bash
hcloud Kafka ShowKafkaLogTask --cli-profile=profileName --project_id=value --instance_id=value --log_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  log_response_list.[N].id
    string    **Definition**
    Log record ID.
    **Range**
    N/A
  log_response_list.[N].instance_id
    string    **Definition**
    Instance ID You can call the API for querying all instances to obtain it. The instance ID is in the response body.
    **Range**
    N/A
  log_response_list.[N].log_group_id
    string    **Definition**
    Log group ID.
    **Range**
    N/A
  log_response_list.[N].log_stream_id
    string    **Definition**
    Log stream ID.
    **Range**
    N/A
  log_response_list.[N].dashboard_id
    string    **Definition**
    Dashboard ID.
    **Range**
    N/A
  log_response_list.[N].status
    string    **Definition**
    Status.
    **Range**
    - **OPEN**
    - **CLOSE**
    - **CLOSING**
    - **OPENING**
  log_response_list.[N].log_type
    string    **Definition**
    Status.
    **Range**
    - **REBALANCE**: rebalancing logs
    - **topic_log**: topic logs
  log_response_list.[N].log_file_name
    string    **Definition**
    Log file name.
    **Range**
    N/A
  log_response_list.[N].created_at
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  log_response_list.[N].updated_at
    integer    **Definition**
    Update time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "log_response_list": [
    {
      "created_at": null,
      "dashboard_id": null,
      "id": "8abfa7b39cbbfbbb019cbd30596b3cc0",
      "instance_id": "c0dbb06c-xxxx-xxxx-xxxx-f0ee2fe223aa",
      "log_file_name": "topic.log",
      "log_group_id": null,
      "log_stream_id": null,
      "log_type": "topic_log",
      "status": "CLOSE",
      "updated_at": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# StartKafkaLogTask

This API is used to enable a log task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/kafka/instances/{{instance_id}}/logs/{{log_type}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --log_task_list.[N].log_file_name
    optional    string    body    **Definition**
    Log file name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --log_task_list.[N].log_group_name
    optional    string    body    **Definition**
    Log group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --log_task_list.[N].log_stream_name
    optional    string    body    **Definition**
    Log stream name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka StartKafkaLogTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka StartKafkaLogTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "log_task_list": [
      {
        "log_file_name": "string",
        "log_group_name": "string",
        "log_stream_name": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "log_type": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka StartKafkaLogTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    ID of enabling a log task.
    **Range**
    N/A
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

# CreateKafkaUserClientQuotaTask

This API is used to submit a task to create user or client quotas for a Kafka instance. A job_id is returned if the task succeeds.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/kafka/{{project_id}}/instances/{{instance_id}}/kafka-user-client-quota`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --client
    optional    string    body    Client ID.
    
    Either the username or the client ID must be specified if the quotas are not applied to all users or clients.
  --client_default
    optional    boolean    body    Whether to use the default client settings.
      - Yes: Apply the quota to all clients. In this case, the client ID cannot be set.
      - No: Apply the quota to specific clients. In this case, set the client ID.
  --consumer_byte_rate
    optional    integer    body    Consumption rate limit. The unit is byte/s.
    
    > Either the production rate limit or the consumption rate limit must be specified.
  --producer_byte_rate
    optional    integer    body    Production rate limit. The unit is byte/s.
  --user
    optional    string    body    Username.
    
    Either the username or the client ID must be specified if the quotas are not applied to all users or clients.
  --user_default
    optional    boolean    body    Whether to use the default user settings.
      - Yes: Apply the quota to all users. In this case, the username cannot be set.
      - No: Apply the quota to specific users. In this case, set the username.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka CreateKafkaUserClientQuotaTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka CreateKafkaUserClientQuotaTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client": "string",
    "client_default": true,
    "consumer_byte_rate": 0,
    "producer_byte_rate": 0,
    "user": "string",
    "user_default": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka CreateKafkaUserClientQuotaTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for creating quotas.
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

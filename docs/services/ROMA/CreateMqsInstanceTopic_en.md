# CreateMqsInstanceTopic

This API is used to create a topic.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --access_policy
    required    string    body    Permission type.
     - **all**: publish+subscribe
     - **pub**: publish
     - **sub**: subscribe
  --app_id
    required    string    body    Application ID.
  --name
    required    string    body    Topic name, which must start with a letter and contains 3 to 200 characters. Only digits, letters, underscores (_), and hyphens (-) are allowed.
  --description
    optional    string    body    Description. A maximum of 1000 characters can be contained.
  --partition
    optional    integer    body    Number of topic partitions, which is used to set the number of concurrently consumed messages.
    
     Value range: 1 to 50.
    
     Default value: 3.
  --replication
    optional    integer    body    Number of replicas, which is used to configure data reliability.
    
     Value range: 1 to 3.
    
     Default value: 3.
    
     > The number of replicas for an instance of the trial edition can only be 1.
  --retention_time
    optional    integer    body    Message retention period. The default value is **72**. Value range: 1 to 720, in hours
  --sensitive_word
    optional    string    body    Sensitive word.
    
     Multiple sensitive words are separated by double vertical bars (||).
  --sync_message_flush
    optional    boolean    body    Whether synchronous flushing is enabled. The default value is **false**. Synchronous flushing compromises performance.
  --sync_replication
    optional    boolean    body    Whether synchronous replication is enabled. After this function is enabled, the **acks** parameter on the producer client must be set to **–1**. Otherwise, this parameter does not take effect.
  --tag
    optional    string    body    Tag corresponding to the permission type.
    
     When the permission type is **all**, publish and subscribe tags are separated by ampersands (&).
    
     Multiple tags are separated by double vertical bars (||).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateMqsInstanceTopic --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateMqsInstanceTopic --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_policy": "all",
    "app_id": "string",
    "description": "string",
    "name": "string",
    "partition": 0,
    "replication": 0,
    "retention_time": 0,
    "sensitive_word": "string",
    "sync_message_flush": true,
    "sync_replication": true,
    "tag": "string"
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
hcloud ROMA CreateMqsInstanceTopic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Topic name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "topic-mqs-test"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListMqsInstanceTopics

This API is used to query a list of topics.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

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
    optional    string    query    Permission type.
     - **all**: publish+subscribe
     - **pub**: publish
     - **sub**: subscribe
  --app_name
    optional    string    query    Application name.
  --limit
    optional    string    query    Maximum number of records to be displayed on a page. By default, all topics are queried.
  --name
    optional    string    query    Topic name.
  --offset
    optional    string    query    Offset of the pagination query. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListMqsInstanceTopics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListMqsInstanceTopics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "access_policy": "value",
    "app_name": "value",
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListMqsInstanceTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  max_partitions
    integer    Total number of partitions.
  permissions.[N]
    array<string>    Operation permissions.
  remain_partitions
    integer    Number of remaining partitions.
  size
    integer    Number of topics to query.
  topics.[N].app_id
    string    Application ID.
  topics.[N].app_name
    string    Application name.
  topics.[N].description
    string    Description.
  topics.[N].external_configs
    object    Other configurations.
  topics.[N].name
    string    Topic name.
  topics.[N].partition
    integer    Number of topic partitions, which is used to set the number of concurrently consumed messages.
  topics.[N].permissions.[N]
    array<string>    Operation permissions.
  topics.[N].policiesOnly
    boolean    Whether only the policies are updated.
  topics.[N].replication
    integer    Number of replicas, which is configured to ensure data reliability.
  topics.[N].retention_time
    integer    Message retention period.
  topics.[N].sensitive_word
    string    Sensitive word.
  topics.[N].sync_message_flush
    boolean    Whether synchronous flushing is enabled. The default value is **false**. Synchronous flushing compromises performance.
  topics.[N].sync_replication
    boolean    Whether synchronous replication is enabled. After this function is enabled, the **acks** parameter on the producer client must be set to **–1**. Otherwise, this parameter does not take effect.
  topics.[N].topic_type
    integer    Topic type.
  total
    integer    Total number of topics.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_partitions": 300,
  "permissions": [
    "modify"
  ],
  "remain_partitions": 37,
  "size": 1,
  "topics": [
    {
      "app_id": "ba1408c8-xxxx-xxxx-xxxx-21a218f4xxxx",
      "app_name": "app-test",
      "description": "",
      "external_configs": {},
      "name": "topic-test",
      "partition": 3,
      "permissions": [
        "read",
        "access",
        "delete",
        "modify"
      ],
      "policiesOnly": false,
      "replication": 3,
      "retention_time": 72,
      "sensitive_word": "",
      "sync_message_flush": false,
      "sync_replication": false,
      "topic_type": 0
    }
  ],
  "total": 91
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

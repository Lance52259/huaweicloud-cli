# ListRocketMqMigrationTask

This API is used to query all migration tasks or a specified migration task of an instance.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/metadata`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --id
    optional    string    query    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Current page size.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**
    Virtual host name.
    **Constraints**
    - When the vhost list is queried, this field can be left empty.
    - When the exchange list is queried, set this field to the name of the vhost to which the exchange belongs.
    - When the queue list is queried, set this field to *vhost of the queue's exchange*-*queue's exchange*, for example, **vhost1-exchange1**.
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Current page, starting from 1.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Query type.
    **Constraints**
    N/A
    **Range**
    - **vhost**: virtual host
    - **exchange**
    - **queue**
    - **all**
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListRocketMqMigrationTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListRocketMqMigrationTask --skeleton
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
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ ListRocketMqMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    **Definition**
    Total number of metadata migration tasks.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  task.[N].id
    string    **Definition**
    ID of a metadata migration task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  task.[N].name
    string    **Definition**
    Name of a metadata migration task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  task.[N].start_date
    string    **Definition**
    Start time of a metadata migration task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  task.[N].status
    string    **Definition**
    Status of a metadata migration task.
    **Constraints**
    N/A
    **Range**
    - **creating**
    - **starting**: The migration is in progress.
    - **failed**
    - **finished**
    **Default Value**
    N/A
  task.[N].type
    string    **Definition**
    Metadata migration type.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: from RocketMQ to RocketMQ.
    - **rabbitToRocket**: from RabbitMQ to RocketMQ.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task": [
    {
      "id": "6cf4dcd3-8471-4139-8b5b-8a3a71f704c7",
      "name": "task-932331847",
      "start_date": "2023-03-13 19:43:32.12",
      "status": "finished",
      "type": "rabbitToRocket"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

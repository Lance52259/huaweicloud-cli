# BatchRestartOrDeleteInstances

This API is used to delete instances in batches.

Deleting an instance will delete the data in the instance without any backup. Exercise caution when performing this operation.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation to be performed on instances. Value: **delete**.
  --all_failure
    optional    string    body    Whether to delete instances that fail to be created.
    
    If this parameter is set to **rabbitmq**, all instances that fail to be created are deleted. In this case, the **instances** parameter in the request can be empty.
  --force_delete
    optional    boolean    body    **Definition**
    Whether to forcibly delete.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes. A forcibly deleted instance does not enter Recycle Bin.
    - **false**: No. The instance is moved to Recycle Bin.
    **Default Value**
    N/A
  --instances.[N]
    optional    array<string>    body    List of instance IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ BatchRestartOrDeleteInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ BatchRestartOrDeleteInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "delete",
    "all_failure": "rabbitmq",
    "force_delete": true,
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RabbitMQ BatchRestartOrDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].result
    string    Operation result:
      - **success**: The operation succeeded.
      - **failed**: The operation failed.
  results.[N].instance
    string    Instance ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "instance": "019cacb7-4ff0-4d3c-9f33-f5f7b7fdc0e6",
      "result": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

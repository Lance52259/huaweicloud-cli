# BatchCreateOrDeleteRocketmqTag

This API is used to add or delete instance tags in batches.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/rocketmq/{{instance_id}}/tags/action`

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
  --action
    required    string    body    Operation. Only lowercase letters are supported.
    - **create**: Tags are created.
    - **delete**: Tags are deleted.
  --tags.[N].key
    required    string    body    Tag key.
    
    - Must be specified.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start or end with a space.
  --tags.[N].value
    required    string    body    Tag value.
    
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start or end with a space.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ BatchCreateOrDeleteRocketmqTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ BatchCreateOrDeleteRocketmqTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "create",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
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
hcloud RocketMQ BatchCreateOrDeleteRocketmqTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

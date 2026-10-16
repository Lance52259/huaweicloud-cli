# BatchCreateOrDeleteRabbitMqTag

This API is used to add or delete instance tags in batches.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `POST /v2/{{project_id}}/rabbitmq/{{instance_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --action
    optional    string    body    Operation. Only lowercase letters are supported.
    - **create**: Tags are created.
    - **delete**: Tags are deleted.
  --tags.[N].key
    optional    string    body    **Definition**
    Tag key.
    **Constraints**
    - Cannot be left blank.
    
    - Must be unique for the same instance.
    
    - Can contain 1 to 128 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    
    - Cannot start with **_sys_**
    
    - Cannot start or end with a space.
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    Tag value.
    **Constraints**
    - Can contain 0 to 255 characters.
    
    - Can contain letters, digits, spaces, and special characters _.:=+-@
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RabbitMQ BatchCreateOrDeleteRabbitMqTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ BatchCreateOrDeleteRabbitMqTag --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RabbitMQ BatchCreateOrDeleteRabbitMqTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

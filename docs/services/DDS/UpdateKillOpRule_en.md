# UpdateKillOpRule

Enables or disables the killOp rule.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/kill-op-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details.  If you do not have an instance, you can call the API used for creating an instance.
  --action
    required    string    body    Enables or disables the killOp rule.
    - enable: enabled The killOp rule of list.
    - disable: disable The killOp rule of list.
  --ids.[N]
    required    array<string>    body    The ID list of killOp rules.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS UpdateKillOpRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS UpdateKillOpRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "ids": [
      {}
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
hcloud DDS UpdateKillOpRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

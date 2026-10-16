# BatchRestartOrDeleteInstances

This API is used to restart or delete instances in batches.

When an instance is being restarted, message retrieval and creation requests of the client will be rejected.

Deleting an instance will delete the data in the instance without any backup. Exercise caution when performing this operation.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    Operation to be performed on instances. The value can be **restart** or **delete**.
  --all_failure
    optional    string    body    Value **kafka** indicates all Kafka instances that fail to be created are to be deleted.
  --force_delete
    optional    boolean    body    Whether to forcibly delete an instance. A forcibly deleted instance does not enter Recycle Bin.
  --instances.[N]
    optional    array<string>    body    List of instance IDs.
```

## Examples

1. Run `hcloud Kafka BatchRestartOrDeleteInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka BatchRestartOrDeleteInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "all_failure": "value",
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

```bash
hcloud Kafka BatchRestartOrDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].result
    string    Operation result.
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

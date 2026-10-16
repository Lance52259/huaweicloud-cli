# RestartOrFlushInstances

This API is used to restart running DCS instances.

 This API can also be used to clear data of DCS Redis 4.0 and 5.0 instances. Cleared data cannot be recovered. Exercise caution when performing this operation.


- Service: DCS (DCS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    string    body    Operation on the instance:
    
     **restart**: force restart
    
     **soft_restart**: restart only the process
    
     **flush**: clear data
     >Only DCS Redis 4.0 and 5.0 instances can be flushed.
  --instances.[N]
    optional    array<string>    body    List of instance IDs.
```

## Examples

1. Run `hcloud DCS RestartOrFlushInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DCS RestartOrFlushInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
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
hcloud DCS RestartOrFlushInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].result
    string    Instance deletion result. Options: **success** and **failed**.
  results.[N].instance
    string    DCS instance ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "instance": "e3a7019c-8824-4c1a-8289-5300f19b9f64",
      "result": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

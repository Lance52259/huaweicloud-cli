# DeleteOpenapiStack

Delete an instance in the northbound invoking scenario.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vapp/v3.0/instances/{{stack_id}}/deletion`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --stack_id
    required    string    path    Stack ID.
  --OpenApiDeleteInstanceRequest
    required    object    body    -
```

## Examples

1. Run `hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "OpenApiDeleteInstanceRequest": "value"
  },
  "path": {
    "stack_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS DeleteOpenapiStack --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history_task_id": "8e543144-5545-4582-903f-197614278209"
}
```

## Common Error Codes

No built-in error code data for this service.

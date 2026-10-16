# ActionDeployment

This API is used to perform operations on application deployments, including executing and stopping a deployment.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/{{application_id}}/deployments-action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --action_type
    required    string    body    Indicates the type of an operation on a deployment. The value can be execute or stop.
  --ids.[N]
    required    array<string>    body    Indicates the deployment ID list. A maximum of 10 IDs are supported.
```

## Examples

1. Run `hcloud ManageOneSCHCS ActionDeployment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ActionDeployment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action_type": "value",
    "ids": [
      {}
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ActionDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "deploy_id": "23baa00b-bade-4473-b147-d73a6cfcc1a7",
      "history_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.

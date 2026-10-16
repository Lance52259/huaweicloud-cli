# CreateClusterGroupPolicyInstance

This API is used to create a fleet policy instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/policyinstance`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --constraintTemplateID
    optional    string    body    Policy template ID
  --enforcementAction
    optional    string    body    Policy enforcement action. The options are **warn** and **deny**.
  --namespaces.[N]
    optional    array<string>    body    Namespace
  --parameters
    optional    object    body    Policy instance parameters
```

## Examples

1. Run `hcloud UCS CreateClusterGroupPolicyInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS CreateClusterGroupPolicyInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "constraintTemplateID": "value",
    "enforcementAction": "value",
    "namespaces": [
      {}
    ],
    "parameters": "value"
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS CreateClusterGroupPolicyInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  jobID
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "jobID": "4882f643-6bb3-48c9-870e-b2a092cf155e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

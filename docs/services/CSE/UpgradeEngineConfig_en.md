# UpgradeEngineConfig

This API is used to update the configuration of an Exclusive ServiceComb engine or a Configuration Center engine

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Default enterprise project: default. Default ID: 0.
  --engine_id
    required    string    path    ID of the engine to be updated.
  --authType
    required    string    body    authType安全认证类型，支持填写NONE和RBAC。
```

## Examples

```bash
hcloud CSE UpgradeEngineConfig --cli-profile=profileName --project_id=value --engine_id=value --authType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the microservice engine to be created.
  name
    string    Name of the microservice engine to be created.
  jobId
    integer    ID of a microservice engine job.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "string",
  "job_id": 0,
  "name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

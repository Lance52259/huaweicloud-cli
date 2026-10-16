# CreateHostCluster

Create a host cluster in the project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/resources/host-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --is_proxy_mode
    required    integer    body    Indicates whether the host cluster is in agent access mode. 1: yes; 0: no
  --name
    required    string    body    Host cluster name
  --os
    required    string    body    Operating system: windows|linux
  --project_id
    required    string    body    Project ID
  --description
    optional    string    body    Description of host cluster
  --slave_cluster_id
    optional    string    body    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
```

## Examples

1. Run `hcloud CodeArtsDeploy CreateHostCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateHostCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "is_proxy_mode": 1,
    "name": "value",
    "os": "value",
    "project_id": "value",
    "slave_cluster_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy CreateHostCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Host cluster ID
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "f3938bd63e354d2bb9d9cf7b5dc3bf95",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

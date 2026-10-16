# ResizeEngine

This API is used to change microservice engine specifications.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/resize`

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
    required    string    path    Engine ID.
  --flavor
    required    string    body    New flavor.
  --inputs.{*}
    optional    string    body    New configuration, which overwrites the **input** parameter of the component.
```

## Examples

1. Run `hcloud CSE ResizeEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE ResizeEngine --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "flavor": "value",
    "inputs": {
      "{*}": "value"
    }
  },
  "path": {
    "engine_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSE ResizeEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Engine ID.
  name
    string    Engine name.
  job_id
    integer    jobID。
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

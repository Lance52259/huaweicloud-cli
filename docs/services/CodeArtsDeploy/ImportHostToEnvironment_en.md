# ImportHostToEnvironment

Importing Hosts to an Environment.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/applications/{{application_id}}/environments/{{environment_id}}/hosts/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    path    Application ID
  --environment_id
    required    string    path    Environment ID
  --group_id
    required    string    body    Host cluster ID
  --host_ids.[N]
    required    array<string>    body    Host ID
```

## Examples

1. Run `hcloud CodeArtsDeploy ImportHostToEnvironment --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ImportHostToEnvironment --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_id": "value",
    "host_ids": [
      {}
    ]
  },
  "path": {
    "application_id": "value",
    "environment_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ImportHostToEnvironment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  result.[N]
    array<string>    Host ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    "c5fa45c92c0849229d003d98f52617eb"
  ],
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

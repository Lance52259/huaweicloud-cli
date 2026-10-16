# UpdateProxySessionConsistence

This API is used to change the proxy session consistency.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/session-consistence`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID of a tenant in a project.
  --proxy_id
    required    string    path    Proxy instance ID of an instance for a tenant.
  --session_consistence
    required    string    body    Session consistency.
    -**true**: Session consistency is enabled.
    -**false**: Session consistency is disabled.
  --consistence_mode
    optional    string    body    Consistency level. The parameter is left blank by default. Its value depends on the **session_consistence** parameter.
    - **session**: session consistency
    - **global**: global consistency
    - **eventual**: eventual consistency
```

## Examples

1. Run `hcloud GaussDB UpdateProxySessionConsistence --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateProxySessionConsistence --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "consistence_mode": "value",
    "session_consistence": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateProxySessionConsistence --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e0fbbfc8-1ac4-4721-b9e9-7dd685c5bdd7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

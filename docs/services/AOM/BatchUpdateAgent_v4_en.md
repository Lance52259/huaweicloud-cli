# BatchUpdateAgent

Batch Upgrade UniAgent

- Service: AOM (AOM)
- API Version: v4
- Request: `POST /v1/{{project_id}}/uniagent-console/upgrade/batch-upgrade`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_list.[N].agent_id
    required    string    body    agent id
  --agent_list.[N].inner_ip
    required    string    body    Host IP address
  --version
    required    string    body    version
```

## Examples

```bash
hcloud AOM BatchUpdateAgent/v4 --cli-profile=profileName --project_id=value --agent_list.[N].agent_id=value --agent_list.[N].inner_ip=value --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  state
    boolean    Execution Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "state": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AOM.32000003",
  "error_msg": "parameter is wrong"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AOM.32000002",
  "error_msg": "has no privilege"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

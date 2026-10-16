# ListNetProxy

Query the network proxy list.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/tree/net/proxy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsArtifact ListNetProxy --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.[N]
    array<string>    **Definition**
    Network proxy list.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "created_time": "string",
      "created_user_id": "string",
      "created_user_name": "string",
      "domain_id": "string",
      "host": "string",
      "host_name": "string",
      "id": 0,
      "is_default": 0,
      "modified_time": "string",
      "modified_user_id": "string",
      "modified_user_name": "string",
      "password": "string",
      "port": 0,
      "region": "string",
      "remark": "string",
      "status": "string",
      "user_name": "string"
    }
  ],
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

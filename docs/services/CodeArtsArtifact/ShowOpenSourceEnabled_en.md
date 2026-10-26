# ShowOpenSourceEnabled

Check whether the central repository is enabled or not.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/opensource/enabled`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CodeArtsArtifact ShowOpenSourceEnabled --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  result
    boolean    **Definition**
    Query result.
    **Range**
    **true**: yes
    **false**: no
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

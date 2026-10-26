# DeleteRelease

This API is used to delete a release.

- Service: CCE (CCE)
- API Version: v3
- Request: `DELETE /cce/cam/v3/clusters/{{cluster_id}}/namespace/{{namespace}}/releases/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CCE DeleteRelease/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition** 
    Result of deleting a release 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"\"Delete release test successfully.\""
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

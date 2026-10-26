# DeleteCIRelationByCondition

Delete the specified CI relationship data

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/tenant-resource/v1/instances/relations/{{relation-name}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --relation-name
    required    string    path    resource relation name
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteCIRelationByCondition --cli-profile=profileName --relation-name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "leftTotalNum": 0
}
```

## Common Error Codes

No built-in error code data for this service.

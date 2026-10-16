# DeleteProxyUnitedWorkload

This API is used to delete a federated workload.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --kind
    required    string    query    Workload type
  --name
    optional    string    query    Workload name
  --namespace
    optional    string    query    Namespace
```

## Examples

1. Run `hcloud UCS DeleteProxyUnitedWorkload --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS DeleteProxyUnitedWorkload --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "clustergroupid": "value"
  },
  "query": {
    "kind": "value",
    "name": "value",
    "namespace": "value"
  }
}
```

```bash
hcloud UCS DeleteProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

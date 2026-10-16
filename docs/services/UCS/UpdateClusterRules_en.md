# UpdateClusterRules

This API is used to associate a cluster with permission policies.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clusters/{{clusterid}}/associatedrules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --ruleIDNamespaces.[N].namespaces.[N]
    optional    array<string>    body    Namespaces related to permission policies
  --ruleIDNamespaces.[N].ruleIDs.[N]
    optional    array<string>    body    Permission policy ID
```

## Examples

1. Run `hcloud UCS UpdateClusterRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateClusterRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ruleIDNamespaces": [
      {
        "namespaces": [
          {}
        ],
        "ruleIDs": [
          {}
        ]
      }
    ]
  },
  "path": {
    "clusterid": "value"
  }
}
```

```bash
hcloud UCS UpdateClusterRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateClusterGroupAssociatedRules

This API is used to update the permission policies associated with a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clustergroups/{{clustergroupid}}/associatedrules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --ruleIDNamespaces.[N].namespaces.[N]
    optional    array<string>    body    Namespaces related to permission policies
  --ruleIDNamespaces.[N].ruleIDs.[N]
    optional    array<string>    body    Permission policy ID
```

## Examples

1. Run `hcloud UCS UpdateClusterGroupAssociatedRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateClusterGroupAssociatedRules --skeleton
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
    "clustergroupid": "value"
  }
}
```

```bash
hcloud UCS UpdateClusterGroupAssociatedRules --cli-profile=profileName --cli-jsonInput=request.json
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

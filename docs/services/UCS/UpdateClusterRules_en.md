# UpdateClusterRules

This API is used to associate a cluster with permission policies.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clusters/{{clusterid}}/associatedrules`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --ruleIDNamespaces.[N].namespaces.[N]
    optional    array<string>    body    Namespaces related to permission policies
  --ruleIDNamespaces.[N].ruleIDs.[N]
    optional    array<string>    body    Permission policy ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateClusterRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateClusterRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateClusterRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

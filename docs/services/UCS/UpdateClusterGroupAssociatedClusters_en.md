# UpdateClusterGroupAssociatedClusters

This API is used to add clusters to a fleet. One or more clusters can be added at the same time. This API cannot be used to remove clusters from a fleet.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clustergroups/{{clustergroupid}}/associatedclusters`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --clusterIds.[N]
    optional    array<string>    body    Cluster IDs for updating information about clusters associated with a fleet
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateClusterGroupAssociatedClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateClusterGroupAssociatedClusters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "clusterIds": [
      {}
    ]
  },
  "path": {
    "clustergroupid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateClusterGroupAssociatedClusters --cli-profile=profileName --cli-jsonInput=request.json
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

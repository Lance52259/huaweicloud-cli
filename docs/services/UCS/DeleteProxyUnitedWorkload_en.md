# DeleteProxyUnitedWorkload

This API is used to delete a federated workload.

- Service: UCS (UCS)
- API Version: v1
- Request: `DELETE /v1/clustergroups/{{clustergroupid}}/unitedworkload`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS DeleteProxyUnitedWorkload --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS DeleteProxyUnitedWorkload --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS DeleteProxyUnitedWorkload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateCluster

This API is used to update a cluster. Currently, only the country/city of attached clusters and on-premises clusters, and the number of worker nodes in a multi-cloud cluster can be updated.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clusters/{{clusterid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterid
    required    string    path    Cluster ID
  --apiVersion
    required    string    body    API version. The value is fixed at **v1** and cannot be changed.
  --kind
    required    string    body    API type. The value is fixed at **Cluster** and cannot be changed.
  --metadata.annotations
    optional    object    body    Cluster annotation
  --spec.city
    optional    string    body    City where the cluster is located
  --spec.country
    optional    string    body    Country where the cluster is located
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "metadata": {
      "annotations": "value"
    },
    "spec": {
      "city": "value",
      "country": "value"
    }
  },
  "path": {
    "clusterid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateCluster --cli-profile=profileName --cli-jsonInput=request.json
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

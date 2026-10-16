# UpdateCluster

This API is used to update a cluster. Currently, only the country/city of attached clusters and on-premises clusters, and the number of worker nodes in a multi-cloud cluster can be updated.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/clusters/{{clusterid}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud UCS UpdateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateCluster --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud UCS UpdateCluster --cli-profile=profileName --cli-jsonInput=request.json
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

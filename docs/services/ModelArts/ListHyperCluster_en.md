# ListHyperCluster

This API is used to obtain details about all hyper clusters. It is used when you need to know the configuration and status of all supernode networks in the system. Before using this API, ensure that you have logged in to the system and have the permission to query hyper cluster details. After the query, the API returns details about all supernode networks, including the ID, name, and subnet information. If you do not have the required permission or the system does not have hyper clusters, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyper-clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    string    query    **Definition**: Hyper cluster type.
    **Constraints**: Optional.
    **Range**
    - **HPS**: Default value, which is used to query the hyper cluster of the HPS model.
    - **ECS**: Query the hyper cluster of the ECS model.
    **Default Value**: **HPS**
```

## Examples

```bash
hcloud ModelArts ListHyperCluster --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hyper_clusters.[N].id
    string    **Definition**: ID of the hyper cluster.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  hyper_clusters.[N].name
    string    **Definition**: Name of the hyper cluster.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  hyper_clusters.[N].network_info.[N].hyper_cluster_subnet_id
    string    **Definition**: Subnet name of the hyper cluster.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  hyper_clusters.[N].network_info.[N].is_default
    boolean    **Definition**: Indicates whether the network is default.
    **Constraints**: N/A
    **Range**
    - **true**: default network
    - **false**: non-default network
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hyper_clusters": [
    {
      "id": "e05f463f-b8d0-4377-bb48-a72c67432590",
      "name": "kat3ned-8-752t.80xlarge.8.matrix-6e35",
      "network_info": [
        {
          "hyper_cluster_subnet_id": "a7f3607c-4d7d-4bd0-b922-5a8f1e3a4f48",
          "is_default": true
        }
      ]
    },
    {
      "id": "c9292bec-40eb-4cac-94ea-d7ce0b7941a5",
      "name": "test-kat3ne-8.48xlarge.8.800t.matrix",
      "network_info": [
        {
          "hyper_cluster_subnet_id": "730a875a-2f98-4d4f-b93e-11ae072173d7",
          "is_default": true
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

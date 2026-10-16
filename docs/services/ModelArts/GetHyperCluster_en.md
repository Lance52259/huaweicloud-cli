# GetHyperCluster

This API is used to obtain the details of a specified hyper cluster instance. It is used when you need to know the configuration and status of a supernode network for management and monitoring. Before using this API, ensure that you have logged in to the system, have the permission to query hyper cluster details, and the specified supernode network exists. After the query, the API returns details about the specified supernode network, including the ID, name, and subnet information. If you do not have the required permission to perform the operation, the specified supernode network does not exist, or the ID is invalid, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dev-servers/hyper-clusters/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Description**: Hyper cluster ID.
    **Constraints**: Mandatory.
    **Range**: 1 to 64 characters.
    **Default Value**: N/A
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
hcloud ModelArts GetHyperCluster --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**: ID of the hyper cluster.
    **Range**: ^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$
  name
    string    **Definition**: Name of the hyper cluster.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  network_info.[N].hyper_cluster_subnet_id
    string    **Definition**: Subnet name of the hyper cluster.
    **Range**: ^[-_.a-zA-Z0-9]{1,64}$
  network_info.[N].is_default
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
  "id": "74437437-6810-43b8-ba20-8f8e5bc034da",
  "name": "test-hps--1107",
  "network_info": [
    {
      "hyper_cluster_subnet_id": "47be1c96-b00c-4cc9-83cb-089893a632b6",
      "is_default": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

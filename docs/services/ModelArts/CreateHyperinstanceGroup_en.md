# CreateHyperinstanceGroup

This API is used to create a hyper group in the system. This API is used in the following scenario: When you need to use the hyper plane network, you can use this API to create a hyper group. Before using this API, ensure that you have logged in to the system and have the permission to create a hyper group, and the required resources have been configured in the system. After the creation is complete, a new hyper plane network is generated, and the details of the hyper plane network are returned, including the ID, name, and parameter plane network ID. If you do not have the required permission, the system does not have the required resources, or the configuration parameters are invalid, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/hyperinstance/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hyperinstance_cluster_id
    required    string    body    **Definition**: Supernode cluster ID.
    **Default Value**: N/A
  --name
    required    string    body    **Definition**: Name of a hyperinstance group.
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts CreateHyperinstanceGroup --cli-profile=profileName --project_id=value --hyperinstance_cluster_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**: Hyper instance group ID.
    **Default Value**: N/A
  name
    string    **Definition**: Name of a hyperinstance group.
    **Default Value**: N/A
  npu_count_limit
    integer    **Definition**: Maximum number of NPUs.
    **Default Value**: N/A
  npu_count
    integer    **Definition**: Number of NPUs.
    **Default Value**: N/A
  hyperinstance_cluster_id
    string    **Definition**: Supernode cluster ID.
    **Default Value**: N/A
  created_at
    integer    **Definition**: Creation time.
    **Default Value**: N/A
  updated_at
    integer    **Definition**: Update time.
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": 1787192569943,
  "hyperinstance_cluster_id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
  "id": "5b814cbf-4ffd-11f0-906a-0255ac10008a",
  "name": "test-hyperinstance-group",
  "npu_count": 4,
  "npu_count_limit": 8,
  "updated_at": 1787192569943
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

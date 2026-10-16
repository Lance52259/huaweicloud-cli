# ShowTrainingFlavorMaxAvailableResource

This API is used to obtain the maximum CPU and memory resources that can be allocated for a specified resource specification in a specified resource pool.
This API applies to the following scenario: When you need to know the upper limit of available resources of a specification in a resource pool before creating a training job, so as to properly select the specification and number of nodes, you can use this API for query. Before using this API, ensure that you have obtained the resource pool ID and resource specification ID, and have the permission to view training resources. After the query is complete, the platform returns the maximum available CPU cores and memory size of the specification in the resource pool. If the resource pool or specification does not exist, or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-pool-flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    query    **Definition**: Resource specification ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --pool_id
    required    string    query    **Definition**: Resource pool ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowTrainingFlavorMaxAvailableResource --cli-profile=profileName --project_id=value --flavor_id=value --pool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cpu_core_num
    integer    **Definition**: Maximum available CPU cores.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  mem_size
    integer    **Definition**: Maximum available memory size, in GB.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu_core_num": 8,
  "mem_size": 32
}
```
### Error response example (HTTP 500)

```json
{
  "error": "get max available resource failed",
  "message": "get pool from os error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

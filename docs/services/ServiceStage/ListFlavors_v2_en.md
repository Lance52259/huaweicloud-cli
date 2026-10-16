# ListFlavors

This API is used to obtain all supported flavors of application resources.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cas/metadata/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ServiceStage ListFlavors/v2 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  flavors
    array    Resource specifications.
  flavors.custom
    boolean    Whether resource specifications are customized.
  flavors.flavor_id
    string    -
  flavors.label
    string    Label.
  flavors.memory_size
    string    Memory limit.
  flavors.memory_size_init
    string    Initial memory value.
  flavors.num_cpu
    string    CPU limit.
  flavors.num_cpu_init
    string    Initial CPU value.
  flavors.storage_size
    string    Storage size.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "custom": false,
      "flavor_id": "MICRO-5G:0.5C:1G",
      "label": "Micro: 5G Storage, 0.5 CPU, 1G Memory",
      "memory_size": "1Gi",
      "memory_size_init": "200Mi",
      "num_cpu": "500m",
      "num_cpu_init": "200m",
      "storage_size": "5G"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

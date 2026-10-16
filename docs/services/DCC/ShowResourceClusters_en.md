# ShowResourceClusters

Obtaining Dedicated Computing Cluster Resources

- Service: DCC (DCC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dcc/resource_clusters`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_type
    optional    string    query    Cluster service type. ecs or bms.
```

## Examples

```bash
hcloud DCC ShowResourceClusters --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_cluster.[N].project_id
    string    -
  dedicated_cluster.[N].availability_zone
    string    -
  dedicated_cluster.[N].host_total
    integer    -
  dedicated_cluster.[N].host_type
    string    -
  dedicated_cluster.[N].service_type
    string    -
  dedicated_cluster.[N].host_properties.cpu_cores
    integer    -
  dedicated_cluster.[N].host_properties.memory_mb
    integer    -
  dedicated_cluster.[N].host_properties.cpu_speed
    string    -
  dedicated_cluster.[N].vcpus_used
    integer    -
  dedicated_cluster.[N].vcpus_total
    integer    -
  dedicated_cluster.[N].memory_mb_used
    integer    -
  dedicated_cluster.[N].memory_mb_total
    integer    -
  dedicated_cluster.[N].flavors.[N]
    array<string>    -
  dedicated_cluster.[N].instance_total
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.

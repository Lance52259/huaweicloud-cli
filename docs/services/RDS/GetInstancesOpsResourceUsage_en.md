# GetInstancesOpsResourceUsage

Query resource usage

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/resource-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. Default en-us.
  --instance_id
    required    string    path    Instance ID
  --resource_type
    optional    string    query    Resource type. Valid values: cpu, mem, disk, disk_week, io.
```

## Examples

```bash
hcloud RDS GetInstancesOpsResourceUsage --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cpu
    string    CPU usage information.
  cpu.contrast
    number    Contrast value.
  cpu.total
    number    Total amount.
  cpu.unit
    string    Unit.
  cpu.value
    number    Current usage.
  disk
    string    Disk usage information.
  disk.contrast
    number    Contrast value.
  disk.total
    number    Total amount.
  disk.unit
    string    Unit.
  disk.value
    number    Current usage.
  io
    string    IO usage information.
  io.contrast
    number    Contrast value.
  io.total
    number    Total amount.
  io.unit
    string    Unit.
  io.value
    number    Current usage.
  mem
    string    Memory usage information.
  mem.contrast
    number    Contrast value.
  mem.total
    number    Total amount.
  mem.unit
    string    Unit.
  mem.value
    number    Current usage.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cpu": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "disk": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "io": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  },
  "mem": {
    "contrast": 0.54,
    "total": 2,
    "unit": "core",
    "value": 1.01
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

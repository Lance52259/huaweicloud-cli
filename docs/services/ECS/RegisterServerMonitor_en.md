# RegisterServerMonitor

This API is used to add an ECS to the monitoring list.

Ceilometer periodically collects monitoring data on the ECSs added to the monitoring list and reports the data to Cloud Eye. The data includes the platform version, CPU, memory, NICs, disks, and hardware version. For example, the plug-in of an SAP ECS periodically obtains monitoring data from Cloud Eye and reports the data to SAP in reports.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v1.0/servers/{{server_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --server_id
    required    string    path    Specifies the ECS ID.
  --monitorMetrics
    required    string    body    Enables monitoring on the ECS.
```

## Examples

```bash
hcloud ECS RegisterServerMonitor --cli-profile=profileName --server_id=value --monitorMetrics=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

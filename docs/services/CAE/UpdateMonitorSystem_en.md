# UpdateMonitorSystem

Update the monitoring system configuration.

- Service: CAE (CAE)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/cae/monitor-system/{{monitor_system_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --monitor_system_id
    required    string    path    Monitoring system configuration ID.
  --api_version
    optional    string    body    API version. Fixed value: v1.
  --kind
    optional    string    body    API type. Fixed value: MonitorSystem.
  --spec.access_key
    optional    string    body    APM 2.0 access key.
  --spec.access_token
    optional    string    body    APM 2.0 OpenTelemetry access token.
  --spec.access_value
    optional    string    body    APM 2.0 access key value.
  --spec.apm_application
    optional    string    body    APM 2.0 application.
  --spec.image_pull_policy
    optional    string    body    Agent image update policy.
  --spec.instrumentation
    optional    string    body    Agent injection mode.
  --spec.type
    optional    string    body    Collection mode.
  --spec.version
    optional    string    body    Enhanced or OpenTelemetry probe version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE UpdateMonitorSystem --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE UpdateMonitorSystem --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_version": "v1",
    "kind": "MonitorSystem",
    "spec": {
      "access_key": "string",
      "access_token": "string",
      "access_value": "string",
      "apm_application": "string",
      "image_pull_policy": "Always",
      "instrumentation": "manual",
      "type": "opentelemetry",
      "version": "string"
    }
  },
  "path": {
    "monitor_system_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE UpdateMonitorSystem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

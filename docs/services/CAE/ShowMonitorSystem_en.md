# ShowMonitorSystem

Obtain the monitoring system configuration.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/monitor-system`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud CAE ShowMonitorSystem --cli-profile=profileName --project_id=value --X-Environment-ID=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: MonitorSystem.
  spec.id
    string    Monitoring system ID.
  spec.type
    string    Collection mode.
  spec.instrumentation
    string    Agent injection mode.
  spec.access_key
    string    APM 2.0 access key.
  spec.access_value
    string    APM 2.0 access key value.
  spec.access_token
    string    APM 2.0 OpenTelemetry access token.
  spec.master_address
    string    Agent access point.
  spec.apm_application
    string    APM 2.0 application.
  spec.version
    string    Enhanced or OpenTelemetry probe version.
  spec.image_pull_policy
    string    Agent image update policy.
  spec.created_at
    string    Creation time.
  spec.updated_at
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"api_version\": \"v1\",\n    \"kind\": \"MonitorSystem\",\n    \"spec\": {\n      \"id\": \"3ae303c7-10e2-497f-8e2c-79b47a******\",\n      \"type\": \"opentelemetry\",\n      \"instrumentation\": \"automatic\",\n      \"access_token\": \"******\",\n      \"apm_application\": \"test\",\n      \"version\": \"1.32.0.14\",\n      \"image_pull_policy\": \"Always\",\n      \"created_at\": \"2023-12-08T13:16:39.606846Z\",\n      \"updated_at\": \"2023-12-10T12:01:12.367968Z\"\n    }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

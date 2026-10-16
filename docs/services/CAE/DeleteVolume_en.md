# DeleteVolume

Unbind cloud storage.

- Service: CAE (CAE)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/cae/volumes/{{id}}`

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
  --id
    required    string    path    Cloud storage ID.
```

## Examples

```bash
hcloud CAE DeleteVolume --cli-profile=profileName --project_id=value --X-Environment-ID=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: Component.
  items.[N].env_id
    string    Environment ID.
  items.[N].env_name
    string    Environment name.
  items.[N].app_id
    string    Application ID.
  items.[N].app_name
    string    Application name.
  items.[N].component_id
    string    Component ID.
  items.[N].component_name
    string    Component name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"items\": [\n    {\n      \"env_id\": \"5d3d1e90-2f5d-4ef1-958b-3fc1ed0b0898\",\n      \"env_name\": \"test\",\n      \"app_id\": \"c904781d-aea0-49d4-b756-9b847a10a437\",\n      \"app_name\": \"test\",\n      \"component_id\": \"f5de88cc-64be-4f70-ac17-db745eb76e67\",\n      \"component_name\": \"test-config\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

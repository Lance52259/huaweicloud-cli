# ListComponentInstances

Obtain the component instance list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/instances`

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
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
```

## Examples

1. Run `hcloud CAE ListComponentInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ListComponentInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE ListComponentInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: ComponentConfiguration.
  items.[N].id
    string    Instance ID.
  items.[N].name
    string    Instance name.
  items.[N].status
    string    Instance status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentInstance\",\n  \"items\": [\n    {\n      \"id\": \"d59a645b-730d-4a1a-951f-822a71dcdb9d\",\n      \"name\": \"test-image-5787bf845c-wzz99\",\n      \"status\": \"creating\"\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

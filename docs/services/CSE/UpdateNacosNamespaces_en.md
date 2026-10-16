# UpdateNacosNamespaces

This API is used to update the nacos namespace.

- Service: CSE (CSE)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/nacos/v1/console/namespaces`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    required    string    header    Enterprise project ID.
  --x-engine-id
    required    string    header    Instance ID of an exclusive microservice engine.
  --namespace
    required    string    query    Namespace ID.
  --namespaceDesc
    required    string    query    Namespace description. The value can contain a maximum of 256 characters.
  --namespaceShowName
    required    string    query    Namespace name. The value can contain a maximum of 128 characters, excluding @, #, $, %, ^, &, and *.
```

## Examples

1. Run `hcloud CSE UpdateNacosNamespaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE UpdateNacosNamespaces --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "namespace": "value",
    "namespaceDesc": "value",
    "namespaceShowName": "value"
  }
}
```

```bash
hcloud CSE UpdateNacosNamespaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

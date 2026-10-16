# GetPluginDefault

Display the list of default plugins included with CSS.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/default`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterId
    required    string    path    Specify the ID of the cluster to be queried.
  --projectId
    required    string    path    Project ID. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
```

## Examples

```bash
hcloud CSS GetPluginDefault/v1 --cli-profile=profileName --clusterId=value --projectId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].pluginName
    string    -
  results.[N].descCN
    string    -
  results.[N].descEN
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

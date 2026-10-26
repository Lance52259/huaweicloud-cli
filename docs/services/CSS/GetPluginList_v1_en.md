# GetPluginList

This interface is used to display a list of custom plugins.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterId
    required    string    path    Specify the cluster ID of the cluster whose name is to be changed.
  --projectId
    required    string    path    Project ID. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
```

## Examples

```bash
hcloud CSS GetPluginList/v1 --cli-profile=profileName --clusterId=value --projectId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

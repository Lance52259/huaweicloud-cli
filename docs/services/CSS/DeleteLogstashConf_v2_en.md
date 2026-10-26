# DeleteLogstashConf

Delete the configuration file.

- Service: CSS (CSS)
- API Version: v2
- Request: `POST /v2.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specify the cluster ID for deleting the configuration file.
  --name
    required    string    body    Configuration file name.
```

## Examples

```bash
hcloud CSS DeleteLogstashConf/v2 --cli-profile=profileName --project_id=value --cluster_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

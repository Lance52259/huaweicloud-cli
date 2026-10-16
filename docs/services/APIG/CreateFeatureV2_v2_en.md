# CreateFeatureV2

This API is used to configure a feature for a gateway.

For details about the supported features and configuration examples, see "Appendix" > "Supported Features" in this document.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/features`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --enable
    required    boolean    body    Indicates whether to enable the feature.
  --name
    required    string    body    Feature name.
  --config
    optional    string    body    Parameter configuration.
```

## Examples

1. Run `hcloud APIG CreateFeatureV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateFeatureV2/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "config": "value",
    "enable": true,
    "name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG CreateFeatureV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "config": "on",
  "enable": true,
  "id": "db9a9260cd3e4a16a9b5747a65d3ffaa",
  "instance_id": "eddc4d25480b4cd6b512f270a1b8b341",
  "name": "app_api_key",
  "update_time": "2020-08-24T01:17:31.041984021Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2000",
  "error_msg": "unrecognized feature app-api-key"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

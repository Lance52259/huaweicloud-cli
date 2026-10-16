# ShowDetailsOfOrchestration

This API is used to query orchestration rule details.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations/{{orchestration_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --orchestration_id
    required    string    path    Orchestration rule ID.
```

## Examples

```bash
hcloud APIG ShowDetailsOfOrchestration/v2 --cli-profile=profileName --project_id=value --instance_id=value --orchestration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "orchestration_create_time": "2023-07-02T12:31:23.353Z",
  "orchestration_id": "yt655e81d9cb4424bf704ef2b0ac7600",
  "orchestration_map": [
    {
      "map_param_range": {
        "range_end": "1000",
        "range_start": "1"
      },
      "mapped_param_value": "1"
    }
  ],
  "orchestration_mapped_param": {
    "mapped_param_location": "header",
    "mapped_param_name": "shared-tag",
    "mapped_param_type": "number"
  },
  "orchestration_name": "orchestration_demo_1",
  "orchestration_strategy": "range",
  "orchestration_update_time": "2023-07-02T13:31:23.353Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:domain_id. Please refer to the support documentation"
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
  "error_code": "APIG.3020",
  "error_msg": "The URL domain does not exist"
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

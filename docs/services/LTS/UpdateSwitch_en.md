# UpdateSwitch

The log aggregation switch can be modified only by the administrator or authorized administrator.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/lts/log-converge-config/switch`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --log_converge_switch
    required    string    query    Switch Parameters
```

## Examples

```bash
hcloud LTS UpdateSwitch --cli-profile=profileName --project_id=value --log_converge_switch=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\"result\"：\"success\"}"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

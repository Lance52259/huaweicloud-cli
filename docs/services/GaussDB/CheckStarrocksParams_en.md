# CheckStarrocksParams

This API is used to compare instance parameters with those in the default template.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/starrocks/comparison`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --source_configuration_id
    required    string    body    ID of the source parameter template to be compared. You can obtain the value through the **ListStarrocksInstanceInfo** API.
```

## Examples

```bash
hcloud GaussDB CheckStarrocksParams --cli-profile=profileName --project_id=value --source_configuration_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  differences.[N].parameter_name
    string    Parameter name.
  differences.[N].source_value
    string    Parameter value in the source parameter template.
  differences.[N].target_value
    string    Parameter value in the target parameter template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "differences": [
    {
      "parameter_name": "thrift_server_max_worker_threads",
      "source_value": "2048",
      "target_value": "4096"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

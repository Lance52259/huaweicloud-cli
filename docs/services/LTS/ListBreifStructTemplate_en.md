# ListBreifStructTemplate

This interface is used to query the abbreviated list of structured templates.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/lts/struct/customtemplate/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud LTS ListBreifStructTemplate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "create_time": 1632897983441,
      "id": "47629e46-287d-478c-8888-xxxxxxxxxxxx",
      "project_id": "2a473356cca5487f8373be89xxxxxxxx",
      "template_name": "jsonTemplate",
      "template_type": "json"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2017",
  "error_msg": "Find struct template failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

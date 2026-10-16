# CreateModelArtsAgency

This API is used to create an agency so that ModelArts can access dependent services such as OBS, SWR, and IEF.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/agency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_name_suffix
    optional    string    body    Agency name suffix.
    
    The parameter contains a maximum of 50 characters.
    
    The agency name prefix is consistently to be **ma_agency**.
    
    For example, if the value of this parameter is **iam-user01**, the name of the created agency is **ma_agency_iam-user01**.
    
    The value of this parameter is left blank by default, indicating that an agency named **modelarts_agency** is created.
```

## Examples

```bash
hcloud ModelArts CreateModelArtsAgency --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "ma_agency_iam-user01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateAntiVirusSwitch

This API is used to modify the antivirus switch.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/anti-virus/switch`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --anti_virus_status
    required    integer    body    **Definition**
    Antivirus switch status.
    **Constraints**
    N/A
    **Range**
    **0**: enabled
    **1**: disabled
    **Default Value**
    N/A
  --object_id
    required    string    body    Protected object ID.
```

## Examples

```bash
hcloud CFW UpdateAntiVirusSwitch --cli-profile=profileName --project_id=value --anti_virus_status=1 --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Data ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DeleteReportProfile

This API is used to delete a security report template.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/report-profile/{{report_profile_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_profile_id
    required    string    path    **Definition**
    Security report template ID, which can be obtained by calling the API for [querying the security report template list]. The value is obtained from **data.records.profile_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW DeleteReportProfile --cli-profile=profileName --project_id=value --report_profile_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Template ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Template name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "f9116386-4ef9-40b5-bc2e-bdd7c17b3650",
    "name": "test"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

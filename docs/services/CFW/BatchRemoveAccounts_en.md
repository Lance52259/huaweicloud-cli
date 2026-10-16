# BatchRemoveAccounts

This API is used to remove accounts in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/system/multi-account/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --accounts.[N].account_id
    optional    string    body    **Definition**
    Account ID, which can be obtained by calling the API for [querying the organization account list]. The value is obtained from **data.id** in the return value.
    **Constraints**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW BatchRemoveAccounts --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Firewall ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Firewall name.
    **Range**
    N/A
  data.trust_service_status
    integer    **Definition**
    Cloud firewall trusted service status.
    **Range**
    1: Enabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "ea0e700f-7ae6-47c1-a8d0-ed4b1acd8e8e",
    "name": "CFW-name"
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

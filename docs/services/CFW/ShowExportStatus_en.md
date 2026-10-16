# ShowExportStatus

This API is used to query the export result.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/acl-rule/export-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object_id
    required    string    query    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ShowExportStatus --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.status
    integer    **Definition**
    Export status.
    **Constraints**
    N/A
    **Range**
    **0**: no tasks
    **1**: The task is waiting.
    **2**: The task is being executed.
    **3**. The task is successful.
    **4**: The task failed.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "bc11e773-35cc-478c-a91c-772ed077e06e",
    "status": 3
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

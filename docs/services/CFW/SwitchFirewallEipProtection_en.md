# SwitchFirewallEipProtection

This API is used for one-click kill switch and one-click restoration.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eip/protect/all/{{fw_instance_id}}/operation`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --bypass_operation
    required    integer    body    Protection operation type. **1** indicates the kill switch (one-click unprotection) is used. **0** indicates one-click protection restoration.
```

## Examples

```bash
hcloud CFW SwitchFirewallEipProtection --cli-profile=profileName --project_id=value --fw_instance_id=value --bypass_operation=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.protection_status
    integer    **Definition**
    Firewall protection status. **0**: normal; **1**: bypassing; **2**: bypassing succeeded; **3**: bypassing failed; **4**: restoring; **5**: restoration failed.
    **Range**
    N/A
  data.id
    string    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.object_id
    string    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  fail_reason
    string    Reason why the one-click kill switch failed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "175572ed-67e8-4837-9776-e2e07080ea45",
    "object_id": "af30c598-b185-4b3e-9271-3d1393acd43e",
    "protection_status": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# DeleteAddressItem

This API is used to delete a member from an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/address-items/{{item_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --item_id
    required    string    path    **Definition**
    Address group member ID, which can be obtained by calling the [API for querying address group members](ListAddressItems.xml). Find the value in **data.records.item_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    optional    string    query    **Definition**
    Firewall ID. This field has been discarded.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW DeleteAddressItem --cli-profile=profileName --project_id=value --item_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    ID of an address group member.
    **Range**
    N/A
  data.name
    string    **Definition**
    IP address.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "0396037e-a0fe-404b-b1ea-37677a1816c0",
    "name": "1.1.1.1"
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

# DeleteAddressSet

This API is used to delete an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/address-sets/{{set_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --set_id
    required    string    path    Address group ID, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
```

## Examples

```bash
hcloud CFW DeleteAddressSet --cli-profile=profileName --project_id=value --set_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Address group ID.
  data.name
    string    IP address group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "cf18f0b1-0ce7-4eb8-83b6-4b33c8448e16",
    "name": "test"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200004",
  "error_msg": "Failed to delete the resource because it is being referenced."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

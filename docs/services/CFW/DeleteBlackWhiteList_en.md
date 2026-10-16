# DeleteBlackWhiteList

This API is used to delete a blacklist or whitelist rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/black-white-list/{{list_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --list_id
    required    string    path    Blacklist or whitelist ID, which can be obtained through the [API for querying the blacklist or whitelist](ListBlackWhiteLists.xml). Find the value in **data.records.list_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
```

## Examples

```bash
hcloud CFW DeleteBlackWhiteList --cli-profile=profileName --project_id=value --list_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Blacklist/Whitelist ID.
  data.name
    string    Name of the blacklist or whitelist. Its value is the address of the blacklist or whitelist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "2eee3fe8-0b9b-49ac-8e7f-eaafa321e99a",
    "name": "1.2.3.4"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "Object not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

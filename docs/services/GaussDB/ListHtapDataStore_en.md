# ListHtapDataStore

This API is used to query HTAP engine resources.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/htap/datastores/{{engine_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. Default value: **en-us**.
    Value:
    - **en-us**
    - **zh-cn**
  --engine_name
    required    string    path    HTAP engine name.
    Value:
    - **star-rocks**
    - **click-house**
```

## Examples

```bash
hcloud GaussDB ListHtapDataStore --cli-profile=profileName --project_id=value --engine_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  datastores.[N].id
    string    DB version ID. The value is unique.
  datastores.[N].name
    string    DB version. Only the two-number major version is returned.
  datastores.[N].kernel_version
    string    DB kernel version. A complete four-number version is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datastores": [
    {
      "id": "38197973-8895-36ed-b853-52daeefb6d3a",
      "kernel_version": "3.1.6.0",
      "name": "3.1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280235",
  "error_msg": "Invalid database type."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

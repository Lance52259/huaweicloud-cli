# ShowFlavorDetail

This API is used to query flavor details.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/flavors/{{flavor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    Flavor ID
```

## Examples

```bash
hcloud CDM ShowFlavorDetail --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Flavor name
  str_id
    string    Flavor ID
  flavor_detail.[N].name
    string    Attribute name. For example: mem, cpu.
  flavor_detail.[N].value
    string    Attribute value
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor_detail": [
    {
      "name": "cpu",
      "value": 8
    },
    {
      "name": "mem",
      "value": 16
    },
    {
      "name": "volumeType",
      "value": "SATA"
    },
    {
      "name": "flavor",
      "value": "s6.2xlarge.2"
    }
  ],
  "name": "cdm.large",
  "str_id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

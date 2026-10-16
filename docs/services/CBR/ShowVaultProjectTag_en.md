# ShowVaultProjectTag

This API is used to query a tenant's tag set in a specific region and of a specific instance type.

 TMS uses this API to list tags created by a tenant to facilitate tag creation and resource filtering on the console.


- Service: CBR (CBR)
- API Version: v1
- Request: `GET /v3/{{project_id}}/vault/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CBR ShowVaultProjectTag --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Key
     It consists of up to 36 characters.
     It cannot be an empty string.
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
  tags.[N].values.[N]
    array<string>    List of values
     It consists of up to 43 characters.
     It can be an empty string.
     [It can contain only Chinese characters, letters, digits, hyphens, and underscores.](tag:hws,hws_hk,fcs_vm,ctc)
     [It can contain only letters, digits, hyphens, and underscores.](tag:dt,ocb,tlf,sbc,g42)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "a",
      "values": "b"
    },
    {
      "key": "string",
      "values": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

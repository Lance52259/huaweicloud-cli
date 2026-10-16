# ListScalingTagInfosByResourceId

This interface is used to query tags of a specified resource in a project.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    path    Specifies the resource type. The option is as follows:
    
    scaling_group_tag: indicates that the resource type is AS groups.
```

## Examples

```bash
hcloud AS ListScalingTagInfosByResourceId --cli-profile=profileName --project_id=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  tags.[N].value
    string    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
  sys_tags.[N].key
    string    Specifies the tag key. It contains a maximum of 36 Unicode characters. It cannot be left blank (This parameter is not verified in the search process.) A maximum of 10 keys are allowed and the key cannot be left blank or an empty string. Each key must be unique.
  sys_tags.[N].value
    string    Specifies tag values. A value contains a maximum of 43 Unicode characters. A key contains a maximum of 10 values. Each value of the same key must be unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "ENV15",
      "value": "ENV15"
    },
    {
      "key": "ENV151",
      "value": "ENV151"
    },
    {
      "key": "ENV152",
      "value": "ENV152"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ChangeLoadbalancerTags

This API is used to batch add tags to or delete tags from a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --action
    required    string    body    **Definition**: Specifies the operation type.
    
    **Constraints**: N/A
    
    **Range**:
    + **create**: adds a tag.
    + **delete**: deletes a tag.
  --tags.[N].key
    required    string    body    **Definition**: Specifies the tag key.
    
    **Constraints**: The key cannot be left blank.
    
    **Range**: A key can contain a maximum of 36 Unicode characters. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
    
    **Default value**: N/A
  --tags.[N].value
    required    string    body    **Definition**: Specifies the tag value.
    
    **Constraints**: The value must be specified when you delete a tag.
    
    **Range**: A value can contain a maximum of 255 Unicode characters. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
    
    **Default value**: N/A
```

## Examples

1. Run `hcloud ELB ChangeLoadbalancerTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ELB ChangeLoadbalancerTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

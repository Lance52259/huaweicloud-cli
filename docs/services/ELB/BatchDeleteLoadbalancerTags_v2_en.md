# BatchDeleteLoadbalancerTags

This API is used to batch delete tags from a load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `POST 01 /v2.0/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    Specifies the load balancer ID.
  --action
    required    string    body    Specifies the operation type.
    The value can only be **delete**, indicating deleting a tag.
  --tags.[N].key
    required    string    body    Specifies the tag key. A key can contain a maximum of 36 Unicode characters. **key** must be specified.
    This parameter is not verified in the search process.
    It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
  --tags.[N].value
    required    string    body    Specifies the tag values. Each value can contain a maximum of 255 Unicode characters. If **values** is an empty list, it indicates **any_value**. All values of a tag key are in the OR relationship. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
```

## Examples

1. Run `hcloud ELB BatchDeleteLoadbalancerTags/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchDeleteLoadbalancerTags/v2 --skeleton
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
hcloud ELB BatchDeleteLoadbalancerTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

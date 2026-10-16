# ShowLoadbalancerTags

This API is used to query all the tags of a load balancer.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2.0/{{project_id}}/loadbalancers/{{loadbalancer_id}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    Specifies the ID of the project where the load balancer is used.
```

## Examples

```bash
hcloud ELB ShowLoadbalancerTags/v2 --cli-profile=profileName --project_id=value --loadbalancer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Specifies the tag key. A key can contain a maximum of 36 Unicode characters. **key** must be specified.
    This parameter is not verified in the search process.
    It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
  tags.[N].value
    string    Specifies the tag values. Each value can contain a maximum of 255 Unicode characters. If **values** is an empty list, it indicates **any_value**. All values of a tag key are in the OR relationship. It cannot contain asterisks (*), angle brackets (< and >), backslashes (\), equal signs (=), commas (,), vertical bars (|), or slashes (/).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    },
    {
      "key": "key2",
      "value": "value3"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

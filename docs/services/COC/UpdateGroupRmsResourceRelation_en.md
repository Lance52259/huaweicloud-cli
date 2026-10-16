# UpdateGroupRmsResourceRelation

Transfer resources.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/group-resource-relations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group_id
    required    string    body    group id
  --id_list.[N]
    required    array<string>    body    resource associated UUID list
```

## Examples

1. Run `hcloud COC UpdateGroupRmsResourceRelation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateGroupRmsResourceRelation --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_id": "value",
    "id_list": [
      {}
    ]
  }
}
```

```bash
hcloud COC UpdateGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    cloudCMDB uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "687df406705dd42025d32667"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

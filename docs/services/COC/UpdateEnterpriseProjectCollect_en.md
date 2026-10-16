# UpdateEnterpriseProjectCollect

Update Enterprise Project Collection.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/enterprise-project-collect`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ep_id_list.[N]
    required    array<string>    body    the selected enterprise projects in the collection configuration form the enterprise project collection list
  --id
    required    string    body    unique id
  --user_id
    optional    string    body    user id
```

## Examples

1. Run `hcloud COC UpdateEnterpriseProjectCollect --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateEnterpriseProjectCollect --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "ep_id_list": [
      {}
    ],
    "id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud COC UpdateEnterpriseProjectCollect --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    cloudcmdb uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "67f377fb82f8e23d90f75574"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

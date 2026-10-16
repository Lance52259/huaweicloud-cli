# RegisterClusterGroup

This API is used to create a fleet. You can select clusters during fleet creation.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --metadata.name
    required    string    body    Fleet name
  --spec.clusterIds.[N]
    optional    array<string>    body    ID of the associated cluster
  --spec.description
    optional    string    body    Fleet description
```

## Examples

1. Run `hcloud UCS RegisterClusterGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS RegisterClusterGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "metadata": {
      "name": "value"
    },
    "spec": {
      "clusterIds": [
        {}
      ],
      "description": "value"
    }
  }
}
```

```bash
hcloud UCS RegisterClusterGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    Fleet UID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "uid": "6efb4a18-2fa4-11ee-ad1d-0255ac1001c4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

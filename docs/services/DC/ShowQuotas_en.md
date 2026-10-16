# ShowQuotas

This API is used to query the usage of resources, for example, how many connections and virtual interfaces have been created.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type.[N]
    optional    array<string>    query    Specifies resource quotas.
    
    - **physicalConnect**: connection quota and used quota
    - **virtualInterface**: virtual-interface quota and used quota
    - [**connectGateway**: connect gateway quota and used quota](tag:hws)
    - [**geip**: global EIP quota and used quota](tag:hws)
    - [**globalDcGateway**: global DC gateway quota and used quota](tag:hws,hws_hk)
    - [**peerLinkPerGdgw**: peer link quota for a global DC gateway and used quota](tag:hws,hws_hk)
```

## Examples

1. Run `hcloud DC ShowQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ShowQuotas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "type.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 300,
        "type": "physicalConnect",
        "used": 60
      }
    ]
  },
  "request_id": "7e41b3413985e7a1de1701fe09cc05c9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateIdP

Delete the IDP.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /mo/api/moauth/v1/idps/{{name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    path    IDP name
  --description
    optional    string    body    description.
  --expandParam.idpScope
    optional    string    body    On the management side or tenant side, the enumerated values are tenant (tenant side) and management (management side).
  --expandParam.isDefaultRedirect
    optional    boolean    body    Redirect by default.
  --parameters
    optional    string    body    parameters.
  --policies
    optional    string    body    policies.
  --protocol
    optional    string    body    protocol.
```

## Examples

1. Run `hcloud ManageOneOCHCS CreateIdP --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateIdP --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "expandParam": {
      "idpScope": "value",
      "isDefaultRedirect": true
    },
    "parameters": "value",
    "policies": "value",
    "protocol": "value"
  },
  "path": {
    "name": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateIdP --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

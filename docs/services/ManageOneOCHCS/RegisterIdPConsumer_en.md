# RegisterIdPConsumer

Register/deregister the IDP.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/{name}/registry"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `POST /mo/api/moauth/v1/idps/{{name}}/registry`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    path    IDP name
  --eventEnable
    optional    string    body    eventEnable.
  --register
    optional    string    body    register.
  --subjectId
    optional    string    body    subjectId.
  --subjectSequence
    optional    string    body    subjectSequence.
  --subjectType
    optional    string    body    subjectType.
```

## Examples

1. Run `hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "eventEnable": "value",
    "register": "value",
    "subjectId": "value",
    "subjectSequence": "value",
    "subjectType": "value"
  },
  "path": {
    "name": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS RegisterIdPConsumer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

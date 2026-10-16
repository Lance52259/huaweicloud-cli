# ShowIdPInfo

Querying the IDP .

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/mo/api/moauth/v1/idps/LOCAL"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /mo/api/moauth/v1/idps/{{name}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    path    IDP name
```

## Examples

```bash
hcloud ManageOneOCHCS ShowIdPInfo --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "createdTime": "2023-10-26T03:11:58Z",
  "description": "test",
  "enabled": false,
  "id": "f938c199-fc5a-4395-3905-5e005b3c23b5",
  "name": "testcas",
  "orgId": "_default",
  "orgName": "_default",
  "protocol": "CAS 2.0",
  "sequence": 107,
  "type": 1,
  "updateTime": "2023-10-26T03:11:58Z"
}
```

## Common Error Codes

No built-in error code data for this service.

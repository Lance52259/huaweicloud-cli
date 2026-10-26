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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    IDP name
```

## Examples

```bash
hcloud ManageOneOCHCS ShowIdPInfo --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

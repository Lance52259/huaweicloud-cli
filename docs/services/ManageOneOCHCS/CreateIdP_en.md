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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS CreateIdP --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS CreateIdP --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS CreateIdP --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

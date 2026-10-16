# ModifyUriMapping

Modify an URI mapping

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"service": "motaskcenterservice","uri": "/rest/task/v3.0/timerRequest/tasks","method": "GET|POST|PUT|DELETE ","var_pattern": "","mode": "FULL","target_serivce": "en-motaskcenterservice","target_protocol": "https","target_uri": "/rest/task/v3.0/timerRequest/tasks"}" -X PUT "https://{endpoint}/silvan/rest/v1.0/uri-mapping/e5c9831cd3294eeda5ba3dd1a0460921"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/uri-mapping/{{uri_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --uri_id
    required    string    path    ID of a URI mapping, the value contains a maximum of 36 characters.
  --method
    required    string    body    Indicates the request method. If multiple request methods are used, The value is a string of 1 to 50 characters without < or >.
  --service
    required    string    body    Indicates the service name.This parameter corresponds to the name parameter in the service table.The value contains 1 to 255 characters. Only letters, digits, underscores (_), hyphens (-), and a single asterisk (*) are allowed.
  --target_service
    required    string    body    Indicates the target service.The value contains 1 to 255 characters. Only letters, digits, underscores (_), hyphens (-), and a single asterisk (*) are allowed.
  --target_uri
    required    string    body    Indicates the southbound URI,the value contains 1 to 512 characters. Angle brackets (<>) are not allowed.
  --uri
    required    string    body    Indicates the northbound URI,The value contains 1 to 512 characters. Angle brackets (<>) are not allowed.
  --mode
    optional    string    body    Indicates the URI matching mode. Value FULL indicates the full matching mode. Value SWA indicates the longest matching mode. The default value is FULL.
  --region_id
    optional    string    body    region Id, The value is a string of 1 to 50 characters without < or >
  --target_protocol
    optional    string    body    Indicates the protocol used for forwarding a request to a service in a region. The value can be http or https.
  --var_pattern
    optional    string    body    pattern,the value contains 0 to 255 characters. Angle brackets (<>) are not allowed.
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyUriMapping --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyUriMapping --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "method": "value",
    "mode": "value",
    "region_id": "value",
    "service": "value",
    "target_protocol": "value",
    "target_service": "value",
    "target_uri": "value",
    "uri": "value",
    "var_pattern": "value"
  },
  "path": {
    "uri_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyUriMapping --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.

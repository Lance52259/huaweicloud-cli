# ModifyLinks

Modify service links.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"key": "message_list","text": "messageList", "iconName": "message","href": "https://{endpoint}","type": "message_center","domainType": "TSI" }" -X PUT "https://{endpoint}/silvan/rest/v1.0/links/{seqId}"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /silvan/rest/v1.0/links/{{seq_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates the language.
  --seq_id
    required    integer    path    The sequence ID of a link, which uniquely identifies the link.
  --href
    required    string    body    The link address, a valid url or domain name
  --key
    required    string    body    The link keyword, The value is a string of 1 to 50 characters without < or >
  --text
    required    string    body    The text of links, The value is a string of 1 to 255 characters without < or >
  --type
    required    string    body    The link type, The value is a string of 1 to 50 characters without < or >
  --domainType
    optional    string    body    The OB information, The value is a string of 0 to 100 characters without < or >
  --iconName
    optional    string    body    The name of link icon, The value is a string of 0 to 255 characters without < or >
  --regionId
    optional    string    body    Indicates the region where the current link resides, The value is a string of 1 to 50 characters without < or >
```

## Examples

1. Run `hcloud ManageOneSCHCS ModifyLinks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ModifyLinks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "domainType": "value",
    "href": "value",
    "iconName": "value",
    "key": "value",
    "regionId": "value",
    "text": "value",
    "type": "value"
  },
  "path": {
    "seq_id": 1
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success"
}
```

## Common Error Codes

No built-in error code data for this service.

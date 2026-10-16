# ListLinks

Query the links of registered services

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/links"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /silvan/rest/v1.0/links`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --Frame-Domain-Type
    optional    string    header    The OB information. This parameter can be left blank, and you are advised to leave it blank. When it is specified, the system queries endpoints based on OB information.
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
  --key
    optional    string    query    The link keyword
  --mode
    optional    string    query    When the condition mode=all is added, query full links, otherwise deweight.
  --region
    optional    string    query    Indicates the links in the current region.
  --type
    optional    string    query    The link type
```

## Examples

1. Run `hcloud ManageOneSCHCS ListLinks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListLinks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "key": "value",
    "mode": "value",
    "region": "value",
    "type": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": [
    {
      "domainType": "TSI",
      "href": "https://{endpoint}",
      "iconName": "message",
      "key": "message_list",
      "regionId": "ap-sg",
      "seqId": 1454754124512,
      "text": "Message List",
      "type": "message_center"
    },
    {
      "domainType": "BR",
      "href": "https://{endpoint}/usercenter",
      "iconName": "text",
      "key": "user_center",
      "regionId": "ap-sg",
      "seqId": 4671751145141,
      "text": "text",
      "type": "common"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.

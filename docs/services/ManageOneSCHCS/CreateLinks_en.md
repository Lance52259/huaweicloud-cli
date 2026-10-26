# CreateLinks

Add service links.

Example of curl calling:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -d "{"key": "message_list","text": "messageList", "iconName": "message","href": "https://{endpoint}","type": "message_center","domainType": "TSI" }" -X POST "https://{endpoint}/silvan/rest/v1.0/links"
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /silvan/rest/v1.0/links`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Frame-Domain-Type
    optional    string    header    The OB information. This parameter can be left blank, and you are advised to leave it blank. When it is specified, the system queries endpoints based on OB information.
  --X-Language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English). The default value is en-us.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateLinks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateLinks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "operate": "success",
  "seqId": 1
}
```

## Common Error Codes

No built-in error code data for this service.

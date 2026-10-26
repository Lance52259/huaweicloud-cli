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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListLinks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListLinks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListLinks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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

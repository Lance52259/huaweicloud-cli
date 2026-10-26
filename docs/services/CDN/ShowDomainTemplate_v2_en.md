# ShowDomainTemplate

Listing Domain Name Templates.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/templates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    string    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1 to 10,000.
    **Default Value**
    30
  --offset
    optional    string    query    **Definition**
    Page number to be queried.
    **Constraints**
    N/A
    **Range**
    0 to 65,535.
    **Default Value**
    0
  --tml_id
    optional    string    query    **Definition**
    Domain name template ID, which can be obtained using this API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tml_name
    optional    string    query    **Definition**
    Domain name template name.
    **Constraints**
    N/A
    **Range**
    - Enter 1 to 100 characters.
    - Use only letters, digits, underscores (_), and hyphens (-).
    
    **Default Value**
    N/A
  --tml_type
    optional    integer    query    **Definition**
    Domain name template type.
    **Constraints**
    N/A
    **Range**
    - 1: system-preset.
    - 2: tenant-defined.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ShowDomainTemplate/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowDomainTemplate/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": "value",
    "offset": "value",
    "tml_id": "value",
    "tml_name": "value",
    "tml_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ShowDomainTemplate/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "account_id": "example****************accountid",
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "create_time": 1700000000000,
      "modify_time": 1700000000000,
      "remark": "this is remark",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

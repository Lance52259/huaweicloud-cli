# ShowAppliedTemplateRecord

Querying Application Records of a Domain Name Template.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/tml-apply-records`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    Number of application records on each page.
    **Constraints**
    N/A
    **Range**
    1 to 10,000.
    **Default Value**
    30
  --offset
    optional    integer    query    **Definition**
    Page number to be queried.
    **Constraints**
    N/A
    **Range**
    0 to 65,535.
    **Default Value**
    0
  --operator_id
    optional    string    query    **Definition**
    Template application record ID, which can be obtained using this API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tml_id
    optional    string    query    **Definition**
    Domain name template ID, which can be obtained by calling the API for listing domain name templates.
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
```

## Examples

1. Run `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "operator_id": "value",
    "tml_id": "value",
    "tml_name": "value"
  }
}
```

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "elements": [
    {
      "account_id": "example****************accountid",
      "apply_time": 1700000000000,
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "operator_id": "example********************tmlid",
      "resources": [
        {
          "domain_name": "www.example.com",
          "error_msg": "",
          "status": "success"
        }
      ],
      "status": "success",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```
### Error response example (HTTP default)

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

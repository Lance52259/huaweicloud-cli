# CreateAccessControlTask

This API is used to create a URL blocking or unblocking task. To use this API, submit a service ticket.
- A single tenant can call this API 10 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/content/access-control-urls/{{action}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    path    **Definition**
    Operation type.
    **Constraints**
    N/A
    **Range**
    - **ban**: blocking
    - **unban**: unblocking
    
    **Default Value**
    N/A
  --access_control_urls.urls.[N]
    required    array<string>    body    A URL must contain http:// or https://. Enter up to 1,000 URLs.
  --access_control_urls.ban_duration
    optional    integer    body    Number of days for blocking URLs. The default value is 7 days. The value ranges from 1 to 30.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN CreateAccessControlTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateAccessControlTask/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_control_urls": {
      "ban_duration": 1,
      "urls": [
        {}
      ]
    }
  },
  "path": {
    "action": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN CreateAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "71xxxxxxxxxxxxxxxxxxxxxxxxxxxxff"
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

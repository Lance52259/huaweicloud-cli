# ListServiceSpecificCredentialsV5

This API is used to query the list of service-specific credentials.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/service-specific-credentials`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned message. The value can be **zh-cn** or **en-us** and is **zh-cn** by default.
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
  --service_name
    optional    string    query    **Definition**
    Service name specified to show corresponding credentials.
    
    **Constraints**
    N/A
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --user_id
    optional    string    query    IAM user ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "service_name": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "string"
  },
  "service_specific_credentials": [
    {
      "created_at": "2026-07-28T11:34:57.812Z",
      "credential_id": "string",
      "credential_mask": "string******string",
      "description": "string",
      "expires_at": "2026-07-28T11:34:57.812Z",
      "service_name": "string",
      "status": "string",
      "user_id": "stringstringstringstringstringstringstringstringstringstringstri",
      "user_name": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

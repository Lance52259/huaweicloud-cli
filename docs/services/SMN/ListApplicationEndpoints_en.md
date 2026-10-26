# ListApplicationEndpoints

This API is used to query the endpoints of an application.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notifications/applications/{{application_urn}}/endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_urn
    required    string    path    Specifies the unique resource identifier of the application. To obtain it, see [Querying an Application](smn_api_57004.xml).
  --enabled
    optional    string    query    Specifies whether a device is enabled. The value is a string and can be true or false.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query.
    
    The number ranges from 1 to 100 and is generally 10, 20, or 50. Specifies the number of resources returned on each page. The default number is 100.
  --offset
    optional    integer    query    Specifies the offset.
    
    If the offset is an integer greater than 0 but less than the number of resources, all resources in excess of this offset will be queried. The default offset is 0.
  --token
    optional    string    query    Specifies the device token, which contains a maximum of 512 bytes.
  --user_data
    optional    string    query    Specifies the description or additional information about the endpoint. The value cannot exceed 2,048 bytes.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMN ListApplicationEndpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMN ListApplicationEndpoints --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_urn": "value",
    "project_id": "value"
  },
  "query": {
    "enabled": "value",
    "limit": 1,
    "offset": 1,
    "token": "value",
    "user_data": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMN ListApplicationEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID, which is unique.
  next_page_flag
    boolean    Specifies whether a link to the next page is provided.
  endpoints.[N].create_time
    string    Specifies the time when the application was created. The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  endpoints.[N].endpoint_urn
    string    Specifies the unique resource ID of an application endpoint.
  endpoints.[N].user_data
    string    Specifies the description or additional information about the endpoint. The value is a UTF-8 encoded string not exceeding 2,048 bytes.
  endpoints.[N].enabled
    string    Specifies whether the endpoint is enabled. The value is a string and can be true or false.
  endpoints.[N].token
    string    Specifies the device token, which contains a maximum of 512 bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "create_time": "2018-01-12T01:25:14Z",
      "enabled": "true",
      "endpoint_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:endpoint-APNS-application_name-62f0bafec61c45fbbb5d0fc6bd696a2d",
      "token": "1f2fda4c1013c47ac4c59bd22379d88e14b07b0ebf47f2f79d1a6b06ed03390d",
      "user_data": "no user data"
    }
  ],
  "next_page_flag": false,
  "request_id": "c90d871f77f7425cae0a8b772a563d17"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

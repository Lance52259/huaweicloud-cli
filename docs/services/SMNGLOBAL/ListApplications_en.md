# ListApplications

This API is used to query the application list.

- Service: SMNGLOBAL (SMNGLOBAL)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/applications`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the tenant's account ID.
  --application_id
    optional    string    query    Specifies the application ID for exact match.
  --limit
    optional    integer    query    Specifies the maximum number of records in each query, that is, the number of resources returned on each page. The number ranges from **1** to **100** and is generally **10**, **20**, or **50**.
  --name
    optional    string    query    Specifies the application name for exact match.
  --offset
    optional    integer    query    Specifies the offset. The offset must be an integer greater than 0 but less than the number of resources. All resources after this offset will be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SMNGLOBAL ListApplications --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SMNGLOBAL ListApplications --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "application_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SMNGLOBAL ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  application_count
    integer    Specifies the number of returned applications. No matter what **offset** and **limit** values you have set in the request, this parameter always shows the total number of applications in your account.
  applications.[N].name
    string    Specifies the application name.
  applications.[N].application_id
    string    Specifies the unique application ID.
  applications.[N].remark
    string    Specifies the application remarks.
  applications.[N].create_time
    string    Specifies the time when the application was created.
  applications.[N].update_time
    string    Specifies when the application was last updated.
  applications.[N].package_name
    string    Name of the package created by the terminal app.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "application_count": 1,
  "applications": [
    {
      "application_id": "054ac1cf2c4a4ec885004e8ad433d788",
      "create_time": "string",
      "name": "smn_app_test",
      "package_name": "com.smn.test",
      "remark": "**Application for testing**",
      "update_time": "string"
    }
  ],
  "request_id": "70d5d41cc5054b039953ddf95998fb0f"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SMN.00020001",
  "error_msg": "Error",
  "request_id": "47e870bb4c6a4766a5c67d15b639c573"
}
```

## Common Error Codes

No built-in error code data for this service.

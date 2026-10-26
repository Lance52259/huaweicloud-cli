# ShowApisBindToApp

This API is used to obtain the list of APIs bound to an app.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-auth/apps/{{app_id}}/auth-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    App ID
  --limit
    optional    string    query    Number of items displayed on one page. The default value is **1000**.
  --offset
    optional    string    query    Sequence number of the page from which data is displayed on multiple pages. The default value is **0**.
  --order
    optional    string    query    Sorting mode of the returned app list. The value can be **asc** and **desc**. The default value is **asc**.
  --service_name
    optional    string    query    Name of the service to which the API belongs. Fuzzy search is supported.
  --sort_by
    optional    string    query    Attribute by which the returned app list is sorted. The options are **app_name**, **created_at**, and **updated_at**. The default value is **app_name**.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowApisBindToApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowApisBindToApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "app_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value",
    "order": "value",
    "service_name": "value",
    "sort_by": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowApisBindToApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apis.[N].api_id
    string    API ID
  apis.[N].api_method
    string    Request method, which can be **GET**, **POST**, **PUT**, **DELETE**, **HEAD**, **PATCH**, **OPTIONS**, or **ANY**. **ANY** is the default value.
  apis.[N].api_name
    string    API name
  apis.[N].api_remark
    string    API description. The value contains a maximum of 255 characters.
  apis.[N].auth_type
    string    API authentication mode. The options are: Enums:
    - **NONE**: no authentication
    - **APP**: App authentication
    - **IAM**: IAM authentication
  apis.[N].predict_url
    string    Prediction URL
  apis.[N].service_id
    string    Service ID
  apis.[N].service_name
    string    Service name
  apis.[N].support_app_code
    boolean    Whether to support the App code
  count
    integer    Number of records.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "api_id": "7e0d272df0e94297b7d4046bada3f158",
      "api_method": "ANY",
      "api_name": "infer_ae20fc9fb37c48c28ebc3f3a638c9f48",
      "predict_url": "https://b86b2d069324491fbd66940e4533b45c.apig.xxxxxx.com/v1/infers/ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
      "service_id": "ae20fc9f-b37c-48c2-8ebc-3f3a638c9f48",
      "service_name": "service-3c02",
      "support_app_code": true
    }
  ],
  "count": 1
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

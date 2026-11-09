# UpdateAuthApiToApigApps

This API is used to update the authorization relationship of an API. The API authentication mode must be App authentication. The user who creates an App must be the creator of the service to which the API belongs, and the request user must have the update permission on the service to which the API belongs.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/services/{{service_id}}/app-auth-apis/{{api_id}}/app-auth-api`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --api_id
    required    string    path    API ID
  --service_id
    required    string    path    ID of the service to which the API belongs
  --apps.[N].app_id
    optional    string    body    App ID, which can be obtained by querying apps
  --workspace_id
    optional    string    body    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts UpdateAuthApiToApigApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts UpdateAuthApiToApigApps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apps": [
      {
        "app_id": "25df548befcd471b94c8e7a3c81c101e"
      }
    ],
    "workspace_id": "string"
  },
  "path": {
    "api_id": "value",
    "project_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts UpdateAuthApiToApigApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  auth_result.[N].api_id
    string    API ID
  auth_result.[N].app_id
    string    App ID, which can be obtained by querying apps
  auth_result.[N].auth_id
    string    Authorization ID, which is empty if the authorization fails
  auth_result.[N].reason
    string    Authorization or authorization cancellation failure reason, which is empty if the authorization is successful
  auth_result.[N].success
    boolean    Whether authorization or authorization cancellation is successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auth_result": [
    {
      "api_id": "logic-api-fe84e858-49ec-41c6-80d7-a34fc22435c2",
      "app_id": "logic-app-9b9acb40-6df6-4623-9f87-e0dae781d867",
      "success": true
    },
    {
      "api_id": "logic-api-fe84e858-49ec-41c6-80d7-a34fc22435c2",
      "app_id": "logic-app-ce0d0a41-451d-4563-94d9-acc75b5e440f",
      "success": true
    }
  ]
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

# CreateApigAppCode

This API is used to create an app code for a specified API Gateway app. Only the user who creates the app can create an app code, and only apps of the shared or dedicated API Gateway can have app codes.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-auth/apps/{{app_id}}/app-code`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    App ID, which can be obtained by calling the API for obtaining the App list.
  --app_name
    required    string    body    App name.
  --app_remark
    optional    string    body    App remarks.
  --workspace_id
    optional    string    body    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateApigAppCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateApigAppCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "string",
    "app_remark": "string",
    "workspace_id": "string"
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateApigAppCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  app.app_codes.[N]
    array<string>    App code list. When **app_type** is **APIC**, this parameter is left blank.
  app.app_id
    string    App ID
  app.app_key
    string    App key
  app.app_name
    string    App name
  app.app_remark
    string    App description, which is left blank by default. The value contains a maximum of 200 characters.
  app.app_secret
    string    App secret key
  app.app_type
    string    App type. Enums:
    - **APIC**: This App is registered with the ROMA Connect gateway.
    - **APIG**: This App is registered with the shared API gateway.
    - **DEDICATE_APIG**: This App is registered with the dedicated API gateway.
  app.bounded_api_count
    integer    Number of APIs bound to the app
  app.created_at
    integer    Time when an app is created
  app.project_id
    string    Project ID
  app.updated_at
    integer    App update time
  app.user_id
    string    ID of the user who creates the app
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app": {
    "app_codes": [
      "6fcc73e9a8d344ce8df47cdd252a532772e9bb762aa74c3ea99f3f2373806174"
    ],
    "app_id": "f29eddd1443e4dceb76898f881c07a4d",
    "app_key": "bcb835430eab4c72bd45e2315d98fdb9",
    "app_name": "app_xq0XT",
    "app_remark": "autotest",
    "app_secret": "80dc4ab97b34456fbf73a04e83164a1b",
    "app_type": "APIG",
    "bounded_api_count": 0,
    "created_at": 1698745606957,
    "project_id": "04f258c84780d5a52f3bc00dc15aa5e7",
    "updated_at": 1703162872355,
    "user_id": "04f258c8fb00d42a1f65c00df88cc4dc"
  }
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

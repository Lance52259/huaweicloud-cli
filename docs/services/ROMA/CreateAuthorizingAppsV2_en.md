# CreateAuthorizingAppsV2

An app cannot access any APIs after being created. To access an API in a specific environment, bind the app to the API in the environment. After this operation, the app can access the API in the environment.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/app-auths`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --api_ids.[N]
    required    array<string>    body    API list. You can specify both self-developed and purchased APIs.
  --app_ids.[N]
    required    array<string>    body    App IDs
  --env_id
    required    string    body    ID of the environment in which the apps will be authorized.
  --auth_blacklist.[N]
    optional    array<string>    body    Green channel authorization whitelist.
    
     This parameter is valid when auth_tunnel is set to GREEN.
  --auth_tunnel
    optional    string    body    Authorization channel type.
     - GREEN: green channel
     - NORMAL: non-green channel
    
     The green channel can be enabled when the green_tunnel feature is enabled. If this field is left blank, the green channel is not used by default.
  --auth_whitelist.[N]
    optional    array<string>    body    Green channel authorization whitelist.
    
     IP addresses in the whitelist can be accessed without authentication information. This parameter takes effect when auth_tunnel is set to GREEN.
  --visit_params.[N].api_id
    optional    string    body    ID of the environment in which the apps will be authorized.
  --visit_params.[N].app_id
    optional    string    body    ID of the app to be authorized.
  --visit_params.[N].visit_param
    optional    string    body    Access parameters.
    
     The value can contain letters, digits, underscores (_), and hyphens (-). Multiple parameters are separated by commas (,). Each parameter must end with a letter or digit and must be unique. The length of a single parameter cannot exceed 255 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateAuthorizingAppsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateAuthorizingAppsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api_ids": [
      {}
    ],
    "app_ids": [
      {}
    ],
    "auth_blacklist": [
      {}
    ],
    "auth_tunnel": "GREEN",
    "auth_whitelist": [
      {}
    ],
    "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
    "visit_params": [
      {
        "api_id": "string",
        "app_id": "string",
        "visit_param": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateAuthorizingAppsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  auths.[N].api_id
    string    API ID.
  auths.[N].app_id
    string    App ID.
  auths.[N].auth_blacklist.[N]
    array<string>    Authorization blacklist for the green channel.
  auths.[N].auth_result.api_name
    string    Name of the API for which authorization fails.
  auths.[N].auth_result.app_name
    string    Name of the API for which authorization fails.
  auths.[N].auth_result.error_code
    string    Error code displayed for an authentication failure.
  auths.[N].auth_result.error_msg
    string    Error message displayed for an authentication failure.
  auths.[N].auth_result.status
    string    Authorization result.
     - SUCCESS
     - SKIPPED
     - FAILED
  auths.[N].auth_role
    string    Authorizer.
     - PROVIDER: API provider
     - CONSUMER: API user
  auths.[N].auth_time
    string    Authorization time.
  auths.[N].auth_tunnel
    string    Authorization channel type.
     - GREEN: green channel
     - NORMAL: non-green channel
    
     If this field is left blank, the green channel is not used by default.
  auths.[N].auth_whitelist.[N]
    array<string>    Green channel authorization whitelist.
    
     IP addresses in the whitelist can access APIs without being authenticated.
  auths.[N].id
    string    Authorization record ID.
  auths.[N].visit_params
    string    Access parameters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "auths": [
    {
      "api_id": "5f918d104dc84480a75166ba99efff21",
      "app_id": "356de8eb7a8742168586e5daf5339965",
      "auth_result": {
        "status": "SUCCESS"
      },
      "auth_role": "PROVIDER",
      "auth_time": "22020-08-04T04:02:22.482227344Z",
      "auth_tunnel": "NORMAL",
      "id": "dd29b33ae4394e3b924b582c6b40880b"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:api_ids. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# InstallAgents

API for install Agent.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/{{application_id}}/agents/install`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --application_id
    required    string    path    Indicates the application ID.
  --adminPwd
    required    string    body    Indicates the admin user password.
  --port
    required    string    body    Indicates the port for login.
  --loginName
    optional    string    body    Indicates the login user.
  --loginPwd
    optional    string    body    Indicates the login user password.
  --resources.[N].bms_id
    optional    string    body    Indicates the login user password.
  --resources.[N].ecs_id
    optional    string    body    Indicates the login user.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS InstallAgents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS InstallAgents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "adminPwd": "value",
    "loginName": "value",
    "loginPwd": "value",
    "port": "value",
    "resources": [
      {
        "bms_id": "value",
        "ecs_id": "value"
      }
    ]
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS InstallAgents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{}
```

## Common Error Codes

No built-in error code data for this service.

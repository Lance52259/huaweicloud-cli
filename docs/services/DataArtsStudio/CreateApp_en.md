# CreateApp

Create an application.
Applications and IAM applications can be created.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/apps`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --apig_instance_id
    optional    string    body    Gateway instance ID
  --apig_type
    optional    string    body    Gateway type
  --app_type
    optional    string    body    Application type
  --description
    optional    string    body    Application description
  --name
    optional    string    body    Application name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateApp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateApp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apig_instance_id": "APIG",
    "apig_type": "APIG",
    "app_type": "APIG",
    "description": "This is the app's description.",
    "name": "app_test_001"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Application ID
  name
    string    Application name
  description
    string    Application description
  app_key
    string    Application key
  app_secret
    string    Application secret
  register_time
    integer    Creation time
  update_time
    integer    Update time
  create_user
    string    Creator
  update_user
    string    User who performs an update
  app_type
    string    Application type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "app_key": "fbbf9462bb434cb4a13ee7d2bb70c418",
  "app_secret": "c1245f01937442e098ffa6ff134cb3dc",
  "app_type": "APP",
  "create_user": "create_user",
  "description": "This is the app's description.",
  "id": "908489209a320df61607355c57c82882",
  "name": "app_test_001",
  "register_time": 1578284788000,
  "update_time": 1578284788000,
  "update_user": "update_user"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

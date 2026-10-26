# AddResourceConfig

Indicates the request body for adding configuration information about an application resource.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/application/v3.0/applications/resource-config`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --order
    required    integer    body    Indicates the tab sequence. The default value is 0.
  --params
    required    string    body    Indicates the configuration information.
  --resource_type
    required    string    body    Indicates the resource type(The type of resources the user wants to add to the application, like CLOUD_VOLUME).
  --show
    required    boolean    body    Indicates whether to display the tabs.
  --cmdb_url
    optional    string    body    Indicates the CMDB URL.
  --extend_params
    optional    string    body    Indicates the extended information.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS AddResourceConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS AddResourceConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cmdb_url": "value",
    "extend_params": "value",
    "order": 1,
    "params": "value",
    "resource_type": "value",
    "show": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS AddResourceConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_type": "CLOUD_ORACLE"
}
```

## Common Error Codes

No built-in error code data for this service.

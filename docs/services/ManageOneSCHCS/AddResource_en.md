# AddResource

Add resources to an application. (supporting ecs,bms)(Deprecated. Use a new interface:/application/v3.1/applications/{application_id}/add-resources)

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/application/v3.0/applications/{{application_id}}/add-resources`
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
  --resources.[N].resource_type
    required    string    body    Indicates the resource type(CLOUD_VM, CLOUD_BMS or customize resource type which can be searched by /rest/application/v3.0/application-configs).
  --resources.[N].cloud_infra_id
    optional    string    body    Indicates the resource pool ID.
  --resources.[N].cloud_resource_type
    optional    string    body    Indicates the cloud resource type.
  --resources.[N].environment_id
    optional    string    body    Indicates the environment ID.
  --resources.[N].ext_primary_key
    optional    string    body    Unique resource ID.
  --resources.[N].id
    optional    string    body    Indicates the resource instance ID.
  --resources.[N].native_id
    optional    string    body    Indicates the resource instance ID.
  --resources.[N].region_id
    optional    string    body    Indicates the region ID.
  --resources.[N].service_id
    optional    string    body    Indicates the service id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS AddResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS AddResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "resources": [
      {
        "cloud_infra_id": "value",
        "cloud_resource_type": "value",
        "environment_id": "value",
        "ext_primary_key": "value",
        "id": "value",
        "native_id": "value",
        "region_id": "value",
        "resource_type": "value",
        "service_id": "value"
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
hcloud ManageOneSCHCS AddResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5aa3a00b-bade-4473-b147-d73a6cfcb212"
}
```

## Common Error Codes

No built-in error code data for this service.

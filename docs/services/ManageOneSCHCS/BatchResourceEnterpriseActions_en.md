# BatchResourceEnterpriseActions

Changing Enterprise Project in Batches.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/v1.0/batch/enterprise/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --actionRequest.[N].action
    optional    string    body    action.
  --actionRequest.[N].cloud_infra_id
    optional    string    body    resource cloudInfraID
  --actionRequest.[N].enterprise_project_id
    optional    string    body    enterprise_project_id.
  --actionRequest.[N].enterprise_project_name
    optional    string    body    enterprise_project_name.
  --actionRequest.[N].project_id
    optional    string    body    project_id.
  --actionRequest.[N].region_id
    optional    string    body    regionID
  --actionRequest.[N].resource_id
    optional    string    body    resource_id.
  --actionRequest.[N].resource_name
    optional    string    body    resource_name.
  --actionRequest.[N].resource_type
    optional    string    body    resource_type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actionRequest": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "enterprise_project_id": "value",
        "enterprise_project_name": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.

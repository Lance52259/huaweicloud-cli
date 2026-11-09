# MigrateResource

This API is used to migrate resources to a target enterprise project.

- Service: EPS (EPS)
- API Version: v1
- Request: `POST /v1.0/enterprise-projects/{{enterprise_project_id}}/resources-migrate`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    required    string    path    ID of the target enterprise project. If enterprise_project_id is set to 0, resources are migrated to the default enterprise project. Note: During the migration, the ID of the current enterprise project to which the resource belongs will be replaced with the ID of the target enterprise project. Therefore, you do not need to specify the ID of the current enterprise project.
  --resource_id
    required    string    body    Resource ID.
  --resource_type
    required    string    body    Resource type.
  --associated
    optional    boolean    body    Whether associated resources are migrated. Currently, only ECS-associated EVS disks and EIPs can be migrated.
  --project_id
    optional    string    body    Project ID. This parameter is mandatory when resource_type is set to a region-level resource.
  --region_id
    optional    string    body    ID of the region to which the resource belongs. This parameter is mandatory for migrating OBS resources.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EPS MigrateResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EPS MigrateResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associated": true,
    "project_id": "string",
    "region_id": "string",
    "resource_id": "string",
    "resource_type": "string"
  },
  "path": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EPS MigrateResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# UpdateAzByInstanceType

This API is used to change the AZ by specifying node types.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/azmigrate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --inst_type
    required    string    path    Type of nodes whose AZ is to be changed. Value:
    - **all**: all node types
    - **ess**: data node
    - **ess-cold**: cold data node
    - **ess-client**: client node
    - **ess-master**: master node
  --agency
    required    string    body    Agency name. You can create an agency to allow CSS to call other cloud services.
  --migrate_type
    required    string    body    AZ migration mode:
    - **multi_az_change**: HA reconstruction
    - **az_migrate**: AZ migration
  --source_az
    required    string    body    AZ where the node is located.
  --target_az
    required    string    body    Destination AZ of nodes.
  --indices_backup_check
    optional    boolean    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateAzByInstanceType/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateAzByInstanceType/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency": "css-test-agency",
    "indices_backup_check": true,
    "migrate_type": "multi_az_change",
    "source_az": "cn-north-4c",
    "target_az": "cn-north-4a,cn-north-4c"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpdateAzByInstanceType/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

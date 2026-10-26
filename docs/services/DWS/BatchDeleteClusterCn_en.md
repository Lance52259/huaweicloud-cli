# BatchDeleteClusterCn

After a cluster is created, the actual number of CNs required changes with service requirements. Therefore, the CN node management function enables users to dynamically adjust the number of CNs based on actual requirements.
- Other O&M operations are not allowed while adding or deleting CN nodes.
- Stop service operations while adding or deleting CN nodes. The operation is recommended during off-peak hours or when the service is interrupted.
- If a fault occurs and rollback fails when adding or deleting CN nodes, the user needs to log in to the backend for processing. For the handling procedure, see the "Cluster Usage > Adding or Deleting CN Rollback Failure" section in Troubleshooting.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/cns/batch-delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    N/A.
  --instances.[N]
    optional    array<string>    body    **Parameter Description**:
    Batch delete CN node ID.
    **Constraints**:
    N/A.
    **Value Range**:
    Not empty.
    **Default Value**:
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS BatchDeleteClusterCn --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS BatchDeleteClusterCn --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instances": [
      {}
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS BatchDeleteClusterCn --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**:
    Batch delete CN node task ID information.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c908185841339ce018414e9944b0020"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

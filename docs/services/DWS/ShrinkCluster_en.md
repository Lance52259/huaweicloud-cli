# ShrinkCluster

This interface is used to scale in a cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/cluster-shrink`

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
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
  --force_backup
    optional    boolean    body    **Parameter Description**: 
    Whether to perform backup before operation. This field is deprecated and no longer takes effect. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    N/A. 
    **Default Value**: 
    N/A.
  --need_agency
    optional    boolean    body    **Parameter Description**: 
    Whether a delegation is required. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    false or true. 
    **Default Value**: 
    false.
  --online
    optional    boolean    body    **Parameter Description**: 
    Whether this is online scale-in. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    false|true. 
    **Default Value**: 
    false.
  --parallel_jobs
    optional    integer    body    **Parameter Description**: 
    Redistribution concurrency configuration. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    1~200. 
    **Default Value**: 
    4.
  --retry
    optional    boolean    body    **Parameter Description**: 
    Whether this is a retry after scale-in failure. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    false|true. 
    **Default Value**: 
    false.
  --shrink_number
    optional    integer    body    **Parameter Description**:
     Number of scale-in nodes. 
    **Constraints**: 
    This value cannot be empty. 
    **Value Range**: 
    Integer greater than 0. 
    **Default Value**: 
    N/A.
  --type
    optional    string    body    **Parameter Description**: 
    Type field. This field is deprecated and no longer takes effect. 
    **Constraints**: 
    N/A. 
    **Value Range**: 
    N/A. 
    **Default Value**: 
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS ShrinkCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS ShrinkCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "force_backup": true,
    "need_agency": true,
    "online": true,
    "parallel_jobs": 0,
    "retry": true,
    "shrink_number": 0,
    "type": "string"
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
hcloud DWS ShrinkCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Parameter Description**:
    Scale-in task ID information.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

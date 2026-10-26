# ShowFactoryJobDependInstances

Provides an external interface to query the upstream and downstream dependency relationships of a job and the responsible persons.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/jobs/{{job_name}}/depend`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --job_name
    required    string    path    Job name. The target job name for querying upstream and downstream dependency relationships.
    The job name is specified by the user when creating the job and can be obtained through the "Query Job List" API.
  --relation
    optional    string    query    Dependency direction to query. Used to specify whether to query direct upstream, direct downstream, or both upstream and downstream relationships.
    Value range:
    - parent: Query direct upstream jobs, i.e., jobs that the current job depends on.
    - child: Query direct downstream jobs, i.e., jobs that depend on the current job.
    - both: Query both direct upstream and direct downstream jobs.
    Default value: both
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowFactoryJobDependInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowFactoryJobDependInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "relation": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowFactoryJobDependInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].job_name
    string    Name of the dependent job.
  [N].job_path
    string    Directory path of the dependent job. Returns "/" when the job is in the root directory.
  [N].depend_layer
    string    Dependency direction between the current job and the target job.
    Value range:
    - parent: The current job is an upstream job of the target job.
    - child: The current job is a downstream job of the target job.
  [N].workspace_name
    string    Workspace name of the dependent job.
  [N].owner
    string    Job owner. The job owner specified when creating the job.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "depend_layer": "child",
    "job_name": "job_1",
    "job_path": "/depend",
    "owner": "zhangsan",
    "workspace_name": "default"
  },
  {
    "depend_layer": "child",
    "job_name": "job_4",
    "job_path": "/depend",
    "owner": "lisi",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_3",
    "job_path": "/depend",
    "owner": "wangwu",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_5",
    "job_path": "/depend",
    "owner": "zhaoliu",
    "workspace_name": "default"
  },
  {
    "depend_layer": "parent",
    "job_name": "job_root_pan",
    "job_path": "/",
    "owner": "tianqi",
    "workspace_name": "default"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.5504",
  "error_msg": "The relation value [invalid] is illegal and currently only supports parent, child, and both."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowFactoryDependInstances

Query the upstream and downstream dependency instances of the job instance.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/factory/instances/{{instance_id}}/depend-instances`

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
  --instance_id
    required    integer    path    Job instance ID, which can be obtained through API for obtaining the job instance list
  --depth
    optional    integer    query    The dependency depth of the queried job instance. The default value is 1. The maximum depth that can be returned in a single query is 50 levels.
  --latest
    optional    boolean    query    If true, returns only the most recent execution instance for each dependent task. If false, returns all historical instances. The default value is true.
  --relation
    optional    string    query    Type of the instances to be queried. The value can be parent, child, or both. The default value is both.
    - parent：direct upstream instance
    - child：direct downstream instance
    - both：direct upstream and downstream instances
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowFactoryDependInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowFactoryDependInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": 1,
    "project_id": "value"
  },
  "query": {
    "depth": 1,
    "latest": true,
    "relation": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowFactoryDependInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  depend_instances_info.[N].id
    integer    Instance ID.
  depend_instances_info.[N].job_id
    integer    Job ID.
  depend_instances_info.[N].job_name
    string    Job name.
  depend_instances_info.[N].directory_path
    string    Job path.
  depend_instances_info.[N].force_success
    boolean    Whether the instance is forcibly executed successfully.
  depend_instances_info.[N].ignore_success
    boolean    Whether the instance execution failure is ignored.
  depend_instances_info.[N].parent_instance_ids.[N]
    array<integer>    ID of the upstream instance.
  depend_instances_info.[N].plan_time
    integer    Planned start time.
  depend_instances_info.[N].running_time
    integer    Running duration, in milliseconds.
    - If the instance is running, the running duration is the current time minus the start time.
    - If the instance has been executed, the running duration is the end time minus the start time.
  depend_instances_info.[N].start_time
    integer    Start time.
  depend_instances_info.[N].end_time
    integer    End time.
  depend_instances_info.[N].status
    string    Instance status.
  depend_instances_info.[N].submit_time
    integer    Submission time.
  depend_instances_info.[N].version
    integer    Version number.
  depend_instances_info.[N].workspace_id
    string    Workspace ID.
  depend_instances_info.[N].workspace_name
    string    Workspace name.
  depend_instances_info.[N].avg_execute_time_ms
    integer    Average Execution Duration, in milliseconds.
  total
    integer    Total number of returned instances.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "depend_instances_info": [
    "string"
  ],
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.0137",
  "error_msg": "Job instance does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

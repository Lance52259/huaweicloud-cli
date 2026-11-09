# CreateExecuteJob

This API is used to add and submit a job in an MRS cluster.

On the **Dashboard** tab of the cluster details page, click **Click to synchronize** on the right of **IAM User Sync** to synchronize IAM users. Then submit a job through this API.

To use the OBS encryption function, perform related configurations by referring to **Managing an Existing Cluster** > **Job Management** > **Using Encrypted OBS Data for Job Running** in the **MRS User Guide** and then call the API to run a job.

The OBS paths, sample files, endpoints, and AK/SK involved in all examples must be obtained in advance and replaced with the actual ones when you submit a request.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/job-executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --job_name
    required    string    body    Job name. It contains 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
     Note:
     Identical job names are allowed but not recommended.
  --job_type
    required    string    body    Job type:
    - MapReduce
    - SparkPython
    - SparkSubmit, jobs of this type are converted to SparkSubmit jobs and then submitted. The job type is displayed as SparkSubmit on the MRS console. You can use SparkSubmit when calling an API to query the job list.
    - HiveScript
    - HiveSql
    - DistCp, importing and exporting data
    - SparkScript
    - SparkSql
    - Flink
  --arguments.[N]
    optional    array<string>    body    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter.
    The parameter contains a maximum of 150,000 characters. It cannot contain special characters ;|&>'<$!\"\ but can be left blank.
    
     Note:
     - If you enter a parameter with sensitive information (such as the login password), the parameter may be exposed in the job details and logs. Exercise caution when performing this operation.
     - If you need to access files stored in OBS via the path starting with **obs://** when submitting a HiveScript or HiveSQL job, search for the **core.site.customized.configs** parameter on the Hive service configuration page, add the endpoint configuration item (fs.obs.endpoint) of OBS, and set the value to the endpoint corresponding to OBS. For details, see [Regions and Endpoints](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0003.html).
  --properties.{*}
    optional    string    body    Program system parameter.
    The parameter contains a maximum of 2,048 characters. It cannot contain special characters ><|'`&!\ but can be left blank.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS CreateExecuteJob/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateExecuteJob/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arguments": [
      {}
    ],
    "job_name": "distCp_test",
    "job_type": "DistCp",
    "properties": {
      "{*}": "value"
    }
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
hcloud MRS CreateExecuteJob/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_submit_result.job_id
    string    Job ID.
  job_submit_result.state
    string    Job submission status.
    Enums:
    - COMPLETE: The job is submitted.
    - FAILED: Failed to submit the job.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_submit_result": {
    "job_id": "44b37a20-ffe8-42b1-b42b-78a5978d7e40",
    "state": "COMPLETE"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "job_submit_result": {
    "error_code": "0168",
    "error_msg": "Related jobs of Hive cannot be submitted."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

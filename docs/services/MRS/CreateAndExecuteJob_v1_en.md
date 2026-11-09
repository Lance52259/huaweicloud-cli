# CreateAndExecuteJob

This API is used to add a job to an MRS cluster and execute the job. This API is incompatible with Sahara.
 For details on how to obtain the cluster ID, see [Querying a Cluster List](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0030.html).

- Service: MRS (MRS)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/jobs/submit-job`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    body    Cluster ID.
  --job_name
    required    string    body    Job name. It contains 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    Note:
    Identical job names are allowed but not recommended.
  --job_type
    required    integer    body    Job type code.
     - 1: MapReduce
     - 2: Spark
     - 3: Hive Script
     - 4: HiveSQL (not supported currently)
     - 5: DistCp, importing and exporting data
     - 6: Spark Script
     - 7: Spark SQL, submitting SQL statements (not supported currently).
  --arguments
    optional    string    body    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter.
    The parameter contains a maximum of 150,000 characters. It cannot contain special characters ;|&>'<$!\"\ but can be left blank.
    
    Note:
    
    When entering a parameter containing sensitive information (for example, login password), you can add an at sign (@) before the parameter name to encrypt the parameter value. This prevents the sensitive information from being persisted in plaintext. Therefore, when you view job information, sensitive information will be displayed as asterisks (*).
    
    Example: username=admin @password=admin_123
  --file_action
    optional    string    body    File operation type. The options are as follows: 
    - export: Export data from HDFS to OBS. 
    - import: Import data from OBS to HDFS.
  --hive_script_path
    optional    string    body    SQL program path. This parameter is needed by Spark Script and Hive Script jobs only, and must meet the following requirements:
    - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&><'$. It cannot be left blank or full of spaces.
    - The path must start with **/** or **s3a://**. The OBS path does not support files or programs encrypted by KMS.
    - The path must end with **.sql**. **sql** is case-insensitive.
  --hql
    optional    string    body    Spark SQL statement. This statement requires Base64 encoding and decoding. "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/" is a standard encoding table, which is used by MRS to conduct Base64 encoding. This parameter value is generated after any letter is added to the beginning of the encoded character string. The system automatically performs decoding to obtain the Spark SQL statement in the background.
    
     Example:
    
     1) On the web UI, enter Spark SQL statement "show tables;".
    
     2) Use "ABCDEFGHILKJMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/" to encode the statement and obtain string "c2hvdyB0YWLsZXM7".
    
     3) Prefix a random letter (for example, g) to string "c2hvdyB0YWLsZXM7" and obtain string "gc2hvdyB0YWLsZXM7".
    
     4) The system automatically decodes that string and obtains Spark SQL statement "show tables;".
  --input
    optional    string    body    Path for inputting data. This path must start with **/** or **s3a://**. Set this parameter to a correct OBS path. The OBS path does not support files or programs encrypted by KMS.
    
     The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --jar_path
    optional    string    body    Path of the JAR or SQL file for program execution. The parameter must meet the following requirements:
    
    - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&><'$. It cannot be left blank or full of spaces.
    - This path must start with **/** or **s3a://**. The OBS path does not support files or programs encrypted by KMS.
    - Spark Script must end with **.sql** while MapReduce and Spark JAR files must end with **.jar**. **sql** and **jar** are case-insensitive.
  --job_log
    optional    string    body    Path for storing job logs that record job running status. This path must start with **/** or **s3a://**. Set it to a correct OBS path.
    
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  --output
    optional    string    body    Path for outputting data. This path must start with **/** or **s3a://**. Set this parameter to a correct OBS path. If the path does not exist, the system automatically creates it.
    
     The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS CreateAndExecuteJob/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateAndExecuteJob/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "arguments": "string",
    "cluster_id": "string",
    "file_action": "string",
    "hive_script_path": "string",
    "hql": "string",
    "input": "string",
    "jar_path": "string",
    "job_log": "string",
    "job_name": "string",
    "job_type": 0,
    "output": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS CreateAndExecuteJob/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  templated
    boolean    Whether job execution objects are generated by job templates.
  created_at
    integer    Creation time, which is a 10-bit timestamp.
  updated_at
    integer    Update time, which is a 10-bit timestamp.
  id
    string    Job ID.
  tenant_id
    string    Project ID. For details on how to obtain the project ID, see [Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0011.html).
  job_id
    string    Job application ID.
  job_name
    string    Job name. It contains 1 to 64 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
     Note:
     Identical job names are allowed but not recommended.
  input_id
    string    Data input ID.
  output_id
    string    Data output ID.
  start_time
    integer    Start time of job execution, which is a 10-bit timestamp.
  end_time
    integer    End time of job execution, which is a 10-bit timestamp.
  cluster_id
    string    Cluster ID.
  engine_job_id
    string    Workflow ID of Oozie.
  return_code
    string    Returned code for an execution result.
  is_public
    boolean    Whether a job is public.
     The current version does not support this function.
  is_protected
    boolean    Whether a job is protected.
     The current version does not support this function.
  group_id
    string    Group ID of a job.
  jar_path
    string    Path of the JAR or SQL file for program execution. The parameter must meet the following requirements:
    
     - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&><'$. It cannot be left blank or full of spaces.
    
     - This path must start with **/** or **s3a://**. The OBS path does not support files or programs encrypted by KMS.
    
     - Spark Script must end with **.sql** while MapReduce and Spark JAR files must end with **.jar**. **sql** and **jar** are case-insensitive.
  input
    string    Path for inputting data. This path must start with **/** or **s3a://**. Set this parameter to a correct OBS path. The OBS path does not support files or programs encrypted by KMS.
    
     The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  output
    string    Path for outputting data. This path must start with **/** or **s3a://**. Set this parameter to a correct OBS path. If the path does not exist, the system automatically creates it.
    
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  job_log
    string    Path for storing job logs that record job running status. This path must start with **/** or **s3a://**. Set it to a correct OBS path.
    
    The parameter contains a maximum of 1,023 characters. It cannot contain special characters ;|&>'<$ but can be left blank.
  job_type
    integer    Job type code.
     - 1: MapReduce
     - 2: Spark
     - 3: Hive Script
     - 4: HiveSQL (not supported currently)
     - 5: DistCp, importing and exporting data
     - 6: Spark Script
     - 7: Spark
     SQL, submitting Spark SQL statements. (Not supported in this API currently.)
    
     Note:
    
     Spark and Hive jobs can be added to only clusters that include Spark and Hive components.
  file_action
    string    Types of file operations, including - export, Export data from HDFS to OBS. - import, Import data from OBS to HDFS.
  arguments
    string    Key parameter for program execution. The parameter is specified by the function of the user's program. MRS is only responsible for loading the parameter.
    The parameter contains a maximum of 150,000 characters. It cannot contain special characters ;|&>'<$!\"\ but can be left blank.
    
    Note:
    
    When entering a parameter containing sensitive information (for example, login password), you can add an at sign (@) before the parameter name to encrypt the parameter value. This prevents the sensitive information from being persisted in plaintext. Therefore, when you view job information, sensitive information will be displayed as asterisks (*).
    
    Example: username=admin @password=admin_123
  hql
    string    Hive & Spark SQL statements.
  job_state
    integer    Job status code.
    
     - 1: Terminated
     - 2: Starting
     - 3: Running
     - 4: Completed
     - 5: Abnormal
     - 6: Error
  job_final_status
    integer    Final job status.
    
     - 0: unfinished
     - 1: terminated due to an execution error
     - 2: executed successfully
     - 3: canceled
  hive_script_path
    string    SQL program path. This parameter is needed by Spark Script and Hive Script jobs only, and must meet the following requirements:
    
     - The parameter contains a maximum of 1,023 characters, which cannot be special characters ;|&><'$. It cannot be left blank or full of spaces.
     - The path must start with **/** or **s3a://**. The OBS path does not support files or programs encrypted by KMS.
     - The path must end with **.sql**. **sql** is case-insensitive.
  create_by
    string    User ID for creating jobs.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  finished_step
    integer    Number of completed steps.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  job_main_id
    string    Main ID of a job.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  job_step_id
    string    Step ID of a job.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  postpone_at
    integer    Delay time, which is a 10-bit timestamp.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  step_name
    string    Step name of a job.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  step_num
    integer    Number of steps.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  task_num
    integer    Number of tasks.
    
    This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  update_by
    string    User ID for updating jobs.
  credentials
    string    Token, which is not supported in the current version.
  user_id
    string    User ID for creating jobs.
    
     This parameter is not used in the current version, but is reserved for compatibility with earlier versions.
  job_configs.{*}
    object    Key-value pair set for saving job running configurations.
  extra.{*}
    object    Authentication information, which is not supported in the current version.
  data_source_urls.{*}
    object    Data source URL.
  info.{*}
    object    Key-value pair set, containing job running information returned by Oozie.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_execution": {
    "arguments": "wordcount",
    "cluster_id": "e955a7a3-d334-4943-a39a-994976900d56",
    "create_by": "b67132be2f054a45b247365647e05af0",
    "created_at": "1496387588",
    "credentials": "",
    "data_source_urls": null,
    "end_time": null,
    "engine_job_id": null,
    "extra": null,
    "file_action": "",
    "finished_step": "0",
    "group_id": "12ee9ae4-6ee1-48c6-bb84-fb0b4f76cf03",
    "hive_script_path": "",
    "hql": "",
    "id": "12ee9ae4-6ee1-48c6-bb84-fb0b4f76cf03",
    "info": null,
    "input": "s3a://mrs-opsadm/input/",
    "input_id": null,
    "is_protected": null,
    "is_public": null,
    "jar_path": "s3a://mrs-opsadm/jarpath/hadoop-mapreduce-examples-2.7.2.jar",
    "job_configs": null,
    "job_final_status": "0",
    "job_id": "",
    "job_log": "s3a://mrs-opsadm/log/",
    "job_main_id": "",
    "job_name": "mrs_test_jobone_20170602_141106",
    "job_state": "2",
    "job_step_id": "",
    "job_type": "1",
    "output": "s3a://mrs-opsadm/output/",
    "output_id": null,
    "postpone_at": "1496387588",
    "return_code": null,
    "start_time": "1496387588",
    "step_name": "",
    "step_num": "0",
    "task_num": "0",
    "templated": false,
    "tenant_id": "c71ad83a66c5470496c2ed6e982621cc",
    "update_by": "b67132be2f054a45b247365647e05af0",
    "updated_at": "1496387588",
    "user_id": "b67132be2f054a45b247365647e05af0"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

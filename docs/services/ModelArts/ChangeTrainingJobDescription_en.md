# ChangeTrainingJobDescription

This API is used to modify the description, event notification, priority, and preemption allowance of an existing training job.
This API is applicable in scenarios where you need to update the description, event notification, priority, or preemption allowance of a training job. Before using this API, ensure that the training job exists and you have the required permissions. After the update, the description, event notification, priority, and preemption allowance of the training job will be updated accordingly. If the training job does not exist or you do not have the required permissions, an error message will be returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/training-jobs/{{training_job_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --description
    optional    string    body    Training job description, which consists of 0 to 256 characters. The default value is **NULL**.
  --endpoints.ssh.key_pair_names.[N]
    optional    array<string>    body    Specifies the SSH key pair name, which can be created and viewed on the “ Key Pair page of the ECS console.
  --metadata.annotation.{*}
    optional    string    body    **Parameter Description**: Advanced feature configurations for the training job. Supported values include:
    - "jupyter-lab/enable": "true" (Enables JupyterLab for the training job.)
    **Constraints**: None.
  --spec.notification.events.[N]
    optional    array<string>    body    **Definition**: Training event that triggers a notification.
    **Constraints**: The options are as follows:
    - **JobStarted**: The job is started.
    - **JobCompleted**: The job is completed.
    - **JobFailed**: The job is failed.
    - **JobTerminated**: The job is terminated.
    - **JobRestarted**: The job is restarted.
    - **JobHanged**: The job is suspended.
    - **JobPreempted**: The job is preempted.
  --spec.notification.topic_urn
    optional    string    body    **Definition**: URN of the selected topic in SMN.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.schedule_policy.preemptible
    optional    boolean    body    **Parameter Description**: Whether the training job can be preempted.
    **Constraints**: None.
    **Value Range**:
    - true: The training job can be preempted.
    - false: The training job cannot be preempted.
    
    **Default Value**: None.
  --spec.schedule_policy.priority
    optional    integer    body    **Parameter Description**: Training job priority.
    **Constraints**:
    - Setting the training job priority is supported only when using a dedicated resource pool.
    - The job priority ranges from 1 to 3. The default priority is 1, and the highest priority is 3.
    - Users with default permissions can select priority 1 or 2. Users granted the permission to set high-priority jobs can select priority 1, 2, or 3.
    
    **Value Range**: 1–3.
    **Default Value**: None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ChangeTrainingJobDescription --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ChangeTrainingJobDescription --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "endpoints": {
      "ssh": {
        "key_pair_names": [
          {}
        ]
      }
    },
    "metadata": {
      "annotation": {
        "{*}": "value"
      }
    },
    "spec": {
      "notification": {
        "events": [
          {}
        ],
        "topic_urn": "string"
      },
      "schedule_policy": {
        "preemptible": true,
        "priority": 1
      }
    }
  },
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ChangeTrainingJobDescription --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

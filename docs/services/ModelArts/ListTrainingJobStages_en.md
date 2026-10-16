# ListTrainingJobStages

This API is used to obtain the process stage information list of a training job on ModelArts.
This API applies to the following scenario: When you need to view the process stage records of a specific training job, you can use this API to obtain the stage information list. Before using this API, ensure that you have obtained the training job ID and have the permission to view the stage information list. After the query is complete, the platform returns the stage information record of the training job. If the training job ID does not exist or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/stages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    **Definition**: Training job ID. For details, see [Obtaining Training Jobs](ListTrainingJobs.xml).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ListTrainingJobStages --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**: Total number of records.
    **Range**: N/A
  running_records.[N].record_order
    integer    **Definition**: Sequence number of a phase record. The sequence number increases in ascending order. The record with the largest sequence number is the latest record.
    **Range**: N/A
  running_records.[N].stages.[N].job_id
    string    **Definition**: Job ID.
    **Range**: N/A
  running_records.[N].stages.[N].name
    string    **Definition**: Name of the main phase.
    **Range**:
    - **scheduling**: job scheduling
    - **preparing**: environment preparation
    - **running**: job running
    - **end**: job ends
  running_records.[N].stages.[N].en_message
    string    **Definition**: Description of the main phase in English.
    **Range**: N/A
  running_records.[N].stages.[N].zh_message
    string    **Definition**: Description of the main phase in Chinese.
    **Range**: N/A
  running_records.[N].stages.[N].start_time
    string    **Definition**: Start time of the main phase.
    **Range**: N/A
  running_records.[N].stages.[N].end_time
    string    **Definition**: End time of the main phase.
    **Range**: N/A
  running_records.[N].stages.[N].stage_order
    integer    **Definition**: Sequence number of the main phase.
    **Range**: [1, 4]
  running_records.[N].stages.[N].sub_stages.[N].name
    string    **Definition**: Sub-phase name.
    **Range**: N/A
  running_records.[N].stages.[N].sub_stages.[N].en_message
    string    **Definition**: Description of the sub-phase in English.
    **Range**: N/A
  running_records.[N].stages.[N].sub_stages.[N].zh_message
    string    **Definition**: Description of the sub-phase in Chinese.
    **Range**: N/A
  running_records.[N].stages.[N].sub_stages.[N].create_time
    string    **Definition**: Start time of the sub-phase.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "running_records": [
    {
      "record_order": 1,
      "stages": [
        {
          "en_message": "Job Scheduling",
          "end_time": "2025-07-05T16:10:11+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "scheduling",
          "stage_order": 1,
          "start_time": "2025-07-05T16:10:06+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:06+08:00",
              "en_message": "Job created",
              "name": "JobSchedulingCreated",
              "zh_message": "Job created"
            },
            {
              "create_time": "2025-07-05T16:10:10.596151+08:00",
              "en_message": "Job resource is Queuing",
              "name": "JobSchedulingOSQueuing",
              "zh_message": "Job resource pool being scheduled"
            },
            {
              "create_time": "2025-07-05T16:10:11+08:00",
              "en_message": "Volcano job scheduled",
              "name": "JobSchedulingCompleted",
              "zh_message": "Volcano job scheduled successfully"
            },
            {
              "create_time": "2025-07-05T16:10:11.717826+08:00",
              "en_message": "Volcano job created",
              "name": "JobSchedulingQueuing",
              "zh_message": "Volcano job created successfully"
            }
          ],
          "zh_message": "Job scheduling"
        },
        {
          "en_message": "Environment Preparing",
          "end_time": "2025-07-05T16:10:37.612406+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "preparing",
          "stage_order": 2,
          "start_time": "2025-07-05T16:10:11+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:11+08:00",
              "en_message": "job environment is starting to prepare",
              "name": "JobPreparingStart",
              "zh_message": "Job environment preparation started"
            },
            {
              "create_time": "2025-07-05T16:10:27+08:00",
              "en_message": "job initializing environment is checking",
              "name": "JobPreparingEnvCheck",
              "zh_message": "The initialization environment pre-checking"
            },
            {
              "create_time": "2025-07-05T16:10:31+08:00",
              "en_message": "code is downloading",
              "name": "JobPreparingCodeDownloading",
              "zh_message": "Training code being downloaded"
            },
            {
              "create_time": "2025-07-05T16:10:37.612406+08:00",
              "en_message": "job environment completed",
              "name": "JobPreparingCompleted",
              "zh_message": "Job environment ready"
            }
          ],
          "zh_message": "Environment preparation"
        },
        {
          "en_message": "Job Running",
          "end_time": "2025-07-05T16:12:27.317809+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "running",
          "stage_order": 3,
          "start_time": "2025-07-05T16:10:37.612406+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:10:37.612406+08:00",
              "en_message": "job is running",
              "name": "JobRunningStart",
              "zh_message": "Job running"
            },
            {
              "create_time": "2025-07-05T16:10:39+08:00",
              "en_message": "training process is starting",
              "name": "JobRunningTrainingStart",
              "zh_message": "Training process started"
            },
            {
              "create_time": "2025-07-05T16:12:22+08:00",
              "en_message": "training process completed",
              "name": "JobRunningCompleted",
              "zh_message": "Training process completed"
            }
          ],
          "zh_message": "Job running"
        },
        {
          "en_message": "Job End",
          "end_time": "2025-07-05T16:12:27.317809+08:00",
          "job_id": "a3d68d17-4185-4057-913c-65052cf15262",
          "name": "end",
          "stage_order": 4,
          "start_time": "2025-07-05T16:12:27.317809+08:00",
          "sub_stages": [
            {
              "create_time": "2025-07-05T16:12:27.317809+08:00",
              "en_message": "Job end, status: Completed",
              "name": "JobEnd",
              "zh_message": "Job completed. The running status is **Completed**."
            }
          ],
          "zh_message": "Job completed"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

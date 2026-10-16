# ShowTrainingJobRoutePlan

This API is used to obtain the route plan (rank mapping) result of a specified training job in a dedicated resource pool with Ascend specifications.
This API applies to the following scenario: When you have created a multi-node (no less than 3 nodes) training job on a dedicated resource pool with Ascend 910 specifications and need to query the actual rank mapping of the job for performance tuning or problem locating, you can use this API to obtain the route plan information. Before using this API, ensure that you have obtained the training job ID and have the permission to view job details. After the query is complete, the platform returns the route plan status and rank mapping result of the job. If the training job does not meet the route plan conditions (not Ascend 910 specifications or fewer than 3 nodes), the API will return the default rank mapping result with the status failed. If the training job ID does not exist or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/route_plan`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowTrainingJobRoutePlan --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**: Training job ID.
    **Range**: N/A
  status
    string    **Definition**: Route plan status.
    **Range**:
    - success: The route plan is successful.
    - failed: The route plan is not executed or does not meet the conditions. The default rank mapping is returned.
  rank_mapping
    string    **Definition**: Rank mapping result, in the format of "newRankId-workerId". Multiple mapping items are separated by commas (,).
    **Constraints**: When the status is failed, the default sequential mapping calculated based on the job specification is returned.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "3faf5c03-aaa1-4cbe-879d-24b05d997347",
  "rank_mapping": "0-0,1-0,2-1,3-1,4-2,5-2,6-3,7-3",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

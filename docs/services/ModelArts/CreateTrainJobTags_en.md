# CreateTrainJobTags

This API is used to create tags for a training job. Tags can be added in batches. If the tag key to be added already exists, the tag value will be overwritten.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/modelarts-training-job/{{training_job_id}}/tags/create`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --tags.[N].key
    required    string    body    **Definition**: Key of a TMS tag.
    **Constraints**: The value can contain at most 128 characters and cannot start or end with **_sys_**. Only letters, digits, spaces, and special characters (_.:=+-@) are allowed.
    **Range**: N/A
    **Default Value**: N/A
  --tags.[N].value
    optional    string    body    **Definition**: Value of a TMS tag.
    **Constraints**: The value can contain at most 255 characters. Only letters, digits, spaces, and special characters (_.:/=+-@) are allowed.
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts CreateTrainJobTags --cli-profile=profileName --project_id=value --training_job_id=value --tags.[N].key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 204) fields:

```text
  tags.[N].key
    string    **Definition**: Key of a TMS tag.
    **Range**: N/A
  tags.[N].value
    string    **Definition**: Value of a TMS tag.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "tags": [
    {
      "key": "111",
      "value": "v2"
    },
    {
      "key": "k3",
      "value": "v2"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# SearchFactoryJobBaselineInfo

This API is used to batch query whether jobs are baseline tasks and the associated baseline information. The baseline attribution information returned by this API depends on the generation of daily baseline instances. Before the baseline instances are generated, the returned baseline information list is empty. Wait until the baseline instances are generated to obtain the complete baseline attribution information.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/factory/aiops/job-baseline-info`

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
  --job_ids.[N]
    required    array<string>    body    **Definition**
    List of job IDs to query.
    **Constraints**
    This parameter is mandatory.
    **Range**
    The list can contain 1 to 100 elements, and each element can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio SearchFactoryJobBaselineInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio SearchFactoryJobBaselineInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio SearchFactoryJobBaselineInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].job_id
    string    **Definition**
    Job ID.
    **Range**
    The value can contain 1 to 64 characters.
  [N].job_name
    string    **Definition**
    Job name. If the job does not exist or is not in the current workspace, the value is empty.
    **Range**
    The value can contain 1 to 1,024 characters.
  [N].baselines.[N].baseline_id
    string    **Definition**
    Baseline ID.
    **Range**
    The value can contain 1 to 64 characters.
  [N].baselines.[N].baseline_name
    string    **Definition**
    Baseline name.
    **Range**
    The value can contain 1 to 1,024 characters.
  [N].baselines.[N].sla_time
    integer    **Definition**
    Baseline commitment time, in milliseconds.
    **Range**
    N/A
  [N].baselines.[N].exp_time
    integer    **Definition**
    Baseline warning time, in milliseconds.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "baselines": [
      {
        "baseline_id": "b001",
        "baseline_name": "Baseline A",
        "exp_time": 1730408400000,
        "sla_time": 1730409600000
      }
    ],
    "job_id": "123456",
    "job_name": "job_test_01"
  },
  {
    "baselines": [],
    "job_id": "123457",
    "job_name": "job_test_02"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLF.6279",
  "error_msg": "Invalid parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

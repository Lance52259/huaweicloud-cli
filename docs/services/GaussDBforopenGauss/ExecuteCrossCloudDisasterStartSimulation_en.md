# ExecuteCrossCloudDisasterStartSimulation

This API is used to enable DR drill on the DR instance.
During the DR drill, the DR instance provides services and the incremental data is temporarily cached in the primary instance. After the drill is complete, the DR instance can perform incremental replay based on the temporarily stored incremental data. If the cached incremental data exceeds the value of this parameter, the DR instance will replay all data after the drill is complete.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/simulation-start`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --disaster_type
    required    string    body    **Definition**:
    DR type.
    **Constraints**:
    N/A
    **Range**:
    stream: streaming DR.
    **Default Value**:
    N/A
  --xlog_keep_ratio
    optional    integer    body    **Definition**:
    Ratio of the log cache space to the available disk space (%).
    **Constraints**:
    This parameter does not take effect for DR instances.
    **Range**:
    1–99
    **Default Value**:
    10 for the primary instance
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterStartSimulation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterStartSimulation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "disaster_type": "stream",
    "xlog_keep_ratio": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterStartSimulation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID. This parameter is returned only when your instance is billed at a pay-per-use basis.
    **Range**:
    N/A
  order_id
    string    **Definition**:
    Order ID. This parameter is returned only when your instance is billed at a yearly/monthly basis.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "9c242441-fdcc-404f-ba78-f7856aed3edf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

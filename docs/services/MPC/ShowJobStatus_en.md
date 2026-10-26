# ShowJobStatus



- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1/{{tenantId}}/jobs/{{jobId}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --jobId
    required    string    path    -
  --tenantId
    required    string    path    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MPC ShowJobStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ShowJobStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "jobId": "value",
    "tenantId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MPC ShowJobStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job.jobId
    string    -
  job.jobType
    integer    -
  job.jobStatus
    integer    -
  job.entities.[N].resourceId
    string    -
  job.entities.[N].resourceName
    string    -
  job.entities.[N].cloudServiceType
    string    -
  job.entities.[N].resourceType
    string    -
  job.entities.[N].resourceSpecCode
    string    -
  job.entities.[N].specType
    string    -
  job.entities.[N].specSize
    number    -
  job.entities.[N].measure
    integer    -
  job.entities.[N].processedTime
    string    -
  job.entities.[N].isMainResource
    integer    -
  job.entities.[N].mainResources.[N].relativeResourceId
    string    -
  job.entities.[N].mainResources.[N].relativeResourceName
    string    -
  job.entities.[N].mainResources.[N].relativeCloudServiceType
    string    -
  job.entities.[N].subResources.[N].relativeResourceId
    string    -
  job.entities.[N].subResources.[N].relativeResourceName
    string    -
  job.entities.[N].subResources.[N].relativeCloudServiceType
    string    -
  job.entities.[N].extendParams
    string    -
  job.beginTime
    string    -
  job.endTime
    string    -
  job.executeCode
    string    -
  job.executeMessage
    string    -
  retCode
    string    -
  retSuccess
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job": {
    "beginTime": "string",
    "endTime": "string",
    "entities": [
      {
        "cloudServiceType": "string",
        "extendParams": "string",
        "isMainResource": 0,
        "mainResources": [
          {
            "relativeCloudServiceType": "string",
            "relativeResourceId": "string",
            "relativeResourceName": "string"
          }
        ],
        "measure": 0,
        "processedTime": "string",
        "resourceId": "string",
        "resourceName": "string",
        "resourceSpecCode": "string",
        "resourceType": "string",
        "specSize": 0,
        "specType": "string",
        "subResources": [
          {
            "relativeCloudServiceType": "string",
            "relativeResourceId": "string",
            "relativeResourceName": "string"
          }
        ]
      }
    ],
    "executeCode": "string",
    "executeMessage": "string",
    "jobId": "string",
    "jobStatus": 0,
    "jobType": 0,
    "subJobs": [
      null
    ]
  },
  "retCode": "string",
  "retSuccess": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListJobs

This API is used to query tasks with the same request ID.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --request_id
    optional    string    query    Specifies the request ID in the response after the task request is issued.Either **request_id** or **request_ids** must be specified. If both **request_id** and **request_ids** are specified, the value of **request_ids** is used.
  --request_ids
    optional    string    query    Specifies the request IDs in the response after the task request is issued. A maximum of 20 request IDs that are separated by commas (,) are allowed.Either **request_id** or **request_ids** must be specified. If both **request_id** and **request_ids** are specified, the value of **request_ids** is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "request_id": "value",
    "request_ids": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  jobs.[N].phone_id
    string    Unique ID of a cloud phone. This parameter is contained in tasks related to cloud phones.
  jobs.[N].server_id
    string    Unique ID of the cloud phone server. This parameter is contained in tasks related to the cloud phone server.
  jobs.[N].node_id
    string    (Discarded) Unique ID of the cloud phone server. This field is included in the cloud phone service.
  jobs.[N].job_id
    string    Specifies the unique ID of a task.
  jobs.[N].begin_time
    string    Task processing start time,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  jobs.[N].end_time
    string    End time of task processing,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  jobs.[N].status
    integer    Task status.
    - 1: running
    - 2: success
    - -1: failure
  jobs.[N].error_code
    string    Task error code.
  jobs.[N].error_msg
    string    Specifies the error message returned for the task.
  jobs.[N].execute_msg
    string    Specifies the content returned after a task is executed. The value can contain a maximum of 1,024 bytes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": "2017-10-25T00:00:00Z",
      "end_time": "2017-10-25T00:00:30Z",
      "error_code": "CPS0005",
      "error_msg": "Phone not found.",
      "job_id": "1564567b8bab40f34711234cb80d0123",
      "node_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "phone_id": "1234567b8bab40ffb711234cb80d0234",
      "server_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "status": -1
    },
    {
      "begin_time": "2017-10-25T00:00:00Z",
      "end_time": "2017-10-25T00:00:32Z",
      "error_code": "",
      "error_msg": "",
      "job_id": "1564567b8bab40f34711234cb80d0456",
      "node_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "phone_id": "abc4567b8bab40ffb711234cb80d0abc",
      "server_id": "1e223c8e-3ad0-4bf0-a837-bc90d4f91d01",
      "status": 2
    }
  ],
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

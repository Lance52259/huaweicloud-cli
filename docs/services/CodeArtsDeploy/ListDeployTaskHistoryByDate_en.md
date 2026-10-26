# ListDeployTaskHistoryByDate

Queries the historical execution records of a specified task in a project based on the start time and end time.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v2/{{project_id}}/task/{{id}}/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Task ID
  --end_date
    required    string    query    End time of a time range. The format is yyyy-MM-dd. The interval between the start time and end time cannot exceed 30 days.
  --page
    required    integer    query    Page number, indicating that the query starts from this page. The value of page is greater than or equal to 1.
  --size
    required    integer    query    Number of items displayed on each page. The value of size is less than or equal to 100.
  --start_date
    required    string    query    Start time of a time range. The format is yyyy-MM-dd. The interval between the start time and end time cannot exceed 30 days.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "page": 1,
    "size": 1,
    "start_date": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListDeployTaskHistoryByDate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].duration
    string    Deployment Duration.
  result.[N].state
    string    Status.
  result.[N].operator
    string    Operator username.
  result.[N].execution_id
    string    Deployment record ID.
  result.[N].start_time
    string    Start time of application deployment.
  result.[N].nickname
    string    Operator Nickname.
  result.[N].end_time
    string    End time of application deployment.
  result.[N].release_id
    integer    Deployment record sequence number.
  result.[N].type
    string    Type.
  total_num
    integer    Total number of historical application deployment records between the start time and end time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "duration": "00:16:53",
      "end_time": "2022-04-15 15:20:17",
      "execution_id": "50f18ce454a64ea5a62a33d56617b831",
      "nickname": "A-B side account",
      "operator": "devcloud_devcloud_l00490255_01",
      "release_id": 20,
      "start_time": "2022-04-15 15:03:24",
      "state": "succeeded",
      "type": "install"
    },
    {
      "duration": "00:15:31",
      "end_time": "2022-04-15 15:18:46",
      "execution_id": "f757fbe93d35494ba0ff73b34e2f79aa",
      "nickname": "A-B side account",
      "operator": "devcloud_devcloud_l00490255_01",
      "release_id": 19,
      "start_time": "2022-04-15 15:03:15",
      "state": "failed",
      "type": "install"
    }
  ],
  "total_num": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListApply

This API is used to query the application list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/applys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_name
    optional    string    query    API name.
  --limit
    optional    integer    query    Number of records to be queried, that is, Y records to be queried.
  --offset
    optional    integer    query    Query start coordinate, that is, skipping the first X records. The value can only be 0 or an integer multiple of limit. If the requirement is not met, the value is rounded down.
  --query_type
    optional    integer    query    Query type. The options are as follows: 0: received application (to be reviewed); 1: received application (reviewed); 2: sent application (development); 3: sent application (invoking).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListApply --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApply --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "api_name": "value",
    "limit": 1,
    "offset": 1,
    "query_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListApply --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of applications that match the query conditions
  records.[N].id
    string    Application ID
  records.[N].api_apply_status
    string    Application status
  records.[N].api_apply_type
    string    Application type
  records.[N].api_id
    string    API ID
  records.[N].api_name
    string    API name
  records.[N].api_using_time
    integer    Expiry time
  records.[N].app_id
    string    App ID
  records.[N].app_name
    string    App name
  records.[N].apply_time
    integer    Application submission time
  records.[N].approval_time
    integer    Approval time
  records.[N].approver_name
    string    Reviewer name
  records.[N].comment
    string    Review comment
  records.[N].user_name
    string    Applicant name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "api_apply_status": "STATUS_TYPE_PASSED",
      "api_apply_type": "APPLY_TYPE_APPLY",
      "api_id": "47046fe7830c1be77cb0dc23bd86afa5",
      "api_name": "api_demo",
      "api_using_time": 1580452617000,
      "app_id": "908489209a320df61607355c57c82882",
      "app_name": "app_demo",
      "apply_time": 1578875421000,
      "approval_time": 1578897421000,
      "approver_name": "Person B",
      "comment": "Passed",
      "id": "a1c93c3cb17d9747fc41df0377b6fe0f",
      "user_name": "Tom"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

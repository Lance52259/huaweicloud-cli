# ListServices

This API is used to querying services.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --created_date_end
    optional    integer    query    Creation end time. The format is timestamp(ms) and the UTC time zone is used.
  --created_date_start
    optional    integer    query    Creation start time. The format is timestamp(ms) and the UTC time zone is used.
  --created_user_name
    optional    string    query    Name of the user who created the product template.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --product_id
    optional    integer    query    ID of the product to which the service belongs. Either product_template_id or product_id must be set.
  --product_template_id
    optional    integer    query    ID of the product template to which the service belongs. Either product_template_id or product_id must be set.
  --service_id
    optional    integer    query    Service ID.
  --service_name
    optional    string    query    Service name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListServices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListServices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "created_date_end": 1,
    "created_date_start": 1,
    "created_user_name": "value",
    "limit": 1,
    "offset": 1,
    "product_id": 1,
    "product_template_id": 1,
    "service_id": 1,
    "service_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].created_datetime
    integer    Creation end time (timestamp, in millisecond). The UTC time zone is used.
  items.[N].created_user.user_id
    string    User ID (reserved).
  items.[N].created_user.user_name
    string    Username.
  items.[N].description
    string    Service description, which contains a maximum of 200 characters.
  items.[N].last_updated_datetime
    integer    Last modification time (timestamp, in millisecond). The UTC time zone is used.
  items.[N].last_updated_user.user_id
    string    User ID (reserved).
  items.[N].last_updated_user.user_name
    string    Username.
  items.[N].product_id
    integer    ID of the product to which a service belongs.
  items.[N].product_template_id
    integer    ID of the product template to which a service belongs.
  items.[N].service_id
    integer    Service ID.
  items.[N].service_name
    string    Service name, which is a string of 2 to 64 characters containing case-sensitive letters, digits, underscores (_), and hyphens (-).
  items.[N].status
    integer    Service status. The options are as follows: 0: enabled; 1: disabled.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "created_datetime": 1607502702474,
      "created_user": {
        "user_id": null,
        "user_name": "user"
      },
      "description": null,
      "last_updated_datetime": 1607572282845,
      "last_updated_user": {
        "user_id": null,
        "user_name": "user"
      },
      "product_id": 122893,
      "product_template_id": null,
      "service_id": 10190,
      "service_name": "s1",
      "status": 0
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-services.queryService]. Parameter is [X-Auth-Token]. Processor is [header].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Not Found"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListNotification

This API is used to query subscription management information of the specified application.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/notifications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    optional    string    query    Application ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset of pagination in pagination query. The query starts from this offset. If the offset is less than 0, the value is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListNotification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListNotification --skeleton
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
    "app_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListNotification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].app_id
    string    Application ID.
  items.[N].instance_id
    string    Instance ID.
  items.[N].notification_id
    integer    Subscription ID.
  items.[N].status
    integer    Subscription management status. The options include 0 (enabled) and 1 (disabled).
  items.[N].topic
    string    Name of the subscribed topic.
  items.[N].type
    integer    Subscription type. The options include 0 (device online), 1 (device offline), 2 (device addition), 3 (device deletion), and 4 (device change).
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "624c8be1-39b6-47b7-941d-c159aced368a-1619602544650-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

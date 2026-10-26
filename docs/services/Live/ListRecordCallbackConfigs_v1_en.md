# ListRecordCallbackConfigs

This API is used to query the list of recording callbacks that meet specific conditions.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/record/callbacks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app
    optional    string    query    Application name.
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100 and defaults to **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --publish_domain
    optional    string    query    Ingest domain name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListRecordCallbackConfigs/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListRecordCallbackConfigs/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "limit": 1,
    "offset": 1,
    "publish_domain": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListRecordCallbackConfigs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elements in the query result.
  callback_config.[N].id
    string    Recording callback ID, which is returned by the server. This parameter does not need to be carried during creation or modification.
  callback_config.[N].publish_domain
    string    Ingest domain name.
  callback_config.[N].app
    string    Application name. To match any application, set this parameter to a wildcard character (*). Exact application matching is preferred. If no application is matched, all applications will be matched.
  callback_config.[N].notify_callback_url
    string    Callback URL for sending recording notifications.
  callback_config.[N].notify_event_subscription.[N]
    array<string>    Type of recording notifications. **RECORD_NEW_FILE_START**: Recording started. **RECORD_FILE_COMPLETE**: Recording file generated. **RECORD_OVER**: Recording completed. **RECORD_FAILED**: Recording failed. The default value is **RECORD_FILE_COMPLETE**.
  callback_config.[N].sign_type
    string    Encryption type.
  callback_config.[N].key
    string    Callback key, which is used for authentication. To ensure user data security, you are advised to set this parameter.
  callback_config.[N].create_time
    string    Creation time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
  callback_config.[N].update_time
    string    Modification time in the format of yyyy-mm-ddThh:mm:ssZ (UTC time).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "callback_config": [
    {
      "app": "*",
      "create_time": "2020-03-02T08:59:45Z",
      "id": "e2fe84def7e476651034ec4b9e92bc30",
      "notify_callback_url": "http://100.95.129.234:8456/base_record_notify",
      "notify_event_subscription": [
        "RECORD_FILE_COMPLETE",
        "RECORD_NEW_FILE_START"
      ],
      "publish_domain": "publish.xxx.com",
      "update_time": "2020-03-09T08:59:45Z"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

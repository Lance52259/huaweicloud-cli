# ListAuditLogDownloadLink

This API is used to obtain the temporary link for downloading full SQL.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instance/{{instance_id}}/auditlog/download-link`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --end_time
    required    string    query    End time, which cannot be later than the current time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  --start_time
    required    string    query    Start time, which cannot be earlier than the instance creation time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  --last_file_name
    optional    string    query    Name of the last file queried last time.
    - If this parameter is specified, the query starts from the file name in alphabetical order.
    - If this parameter is not specified, the query starts from the first file.
  --limit
    optional    integer    query    Number of files returned in one query.
    
    Default value: **10**. Value: an integer ranging from 1 to 50.
  --node_id
    optional    string    query    Node ID.
    - If this parameter is specified, the link is only used for downloading full SQL of the node.
    - If this parameter is not specified, the link is used for downloading full SQL of all nodes of the instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListAuditLogDownloadLink --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListAuditLogDownloadLink --skeleton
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
    "end_time": "value",
    "last_file_name": "value",
    "limit": 1,
    "node_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListAuditLogDownloadLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  files.[N].name
    string    File name.
  files.[N].size
    integer    File size, in KB.
  files.[N].updated_time
    string    Time when the SQL file was last modified. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
  files.[N].download_link
    string    File download link.
  files.[N].link_expired_time
    string    Link expiration time. The format is yyyy-mm-ddThh:mm:ssZ.
    
    **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, "+0100" is displayed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "files": [
    {
      "download_link": "https://obs.obs.domainname.com/bucketname/userid_instanceid/20230706/SQLAudit/xxxxxx",
      "link_expired_time": "2023-07-13T012:30:36+0800",
      "name": "20230706023359_669a94abef9f4979b2dfba92f48f4042in07_b051c8f7b98f4deeaf88ba97c8daba9dno07_SQLAudit_903bdbb6-1ba5-11ee-8b97-fa163ef0f8c2",
      "size": 928,
      "updated_time": "2023-07-06T02:43:57+0800"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

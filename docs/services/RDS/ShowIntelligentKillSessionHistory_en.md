# ShowIntelligentKillSessionHistory

query intelligent kill session history

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/ops/intelligent-kill-session/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance id
  --end_time
    optional    integer    query    query end time
  --page_num
    optional    integer    query    query page number
  --page_size
    optional    integer    query    query page size
  --start_time
    optional    integer    query    query start time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ShowIntelligentKillSessionHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ShowIntelligentKillSessionHistory --skeleton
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
    "end_time": 1,
    "page_num": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ShowIntelligentKillSessionHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "history": [
    {
      "download_link": "https://dbsbucket-0-cn-southwest-244-f36a91159fbd44d8927e100fa8695ee5.obs.cn-southwest-244.ulanqab.huawei.com:443/0cf6f193231e41feac6deabbf6620274_instanceId_aa650a108f034e83b24486fd1ff7be2fin01_OneClickKillSession/1753061903381_1753061905_1753061905.tar.gz?AWSAccessKeyId=A73CYSZNIARONC64E7ZR\u0026Expires=1753106674\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=e7R4UJyS6nvFqm%2FY8ygEBDRwEcw%3D",
      "end_time": 1753061905,
      "start_time": 1753061905,
      "task_id": "1753061903381"
    },
    {
      "download_link": "https://dbsbucket-0-cn-southwest-244-f36a91159fbd44d8927e100fa8695ee5.obs.cn-southwest-244.ulanqab.huawei.com:443/0cf6f193231e41feac6deabbf6620274_instanceId_aa650a108f034e83b24486fd1ff7be2fin01_OneClickKillSession/1753104595497_1753104597_1753104597.tar.gz?AWSAccessKeyId=A73CYSZNIARONC64E7ZR\u0026Expires=1753106674\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=1Di7%2F%2FzBDDuTeL%2BZ9pJ4Beajkts%3D",
      "end_time": 1753104597,
      "start_time": 1753104597,
      "task_id": "1753104595497"
    }
  ],
  "total_count": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

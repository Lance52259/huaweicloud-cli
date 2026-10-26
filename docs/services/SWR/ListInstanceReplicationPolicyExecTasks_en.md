# ListInstanceReplicationPolicyExecTasks

Get list of images for image synchronization policy execution tasks

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/replication/executions/{{execution_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    integer    path    Synchronization policy execution record ID
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceReplicationPolicyExecTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceReplicationPolicyExecTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "execution_id": 1,
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceReplicationPolicyExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    integer    Task ID
  tasks.[N].execution_id
    integer    Execution task ID
  tasks.[N].resource_type
    string    Resource type
  tasks.[N].src_resource
    string    Source resource
  tasks.[N].dst_resource
    string    Destination resource
  tasks.[N].operation
    string    Operation type
  tasks.[N].job_id
    string    Harbor task ID
  tasks.[N].status
    string    Status
  tasks.[N].StatusRevision
    integer    Status revision
  tasks.[N].start_time
    string    Start time
  tasks.[N].end_time
    string    End time
  total
    integer    Total number of synchronization policy execution tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "StatusRevision": 1612598465,
      "end_time": "2021-02-06T08:34:46Z",
      "execution_id": 83,
      "id": 1927,
      "job_id": "3541b99f9e562586ffbf3445",
      "resource_type": "artifact",
      "src_resource": "{\"type\":\"artifact\",\"metadata\":{\"repository\":{\"name\":\"root/nats\",\"metadata\":{\"auto_scan\":\"true\",\"enable_content_trust\":\"false\",\"prevent_vul\":\"false\",\"public\":\"false\",\"retention_id\":\"2\",\"reuse_sys_cve_allowlist\":\"true\",\"severity\":\"low\"}},\"artifacts\":[{\"type\":\"IMAGE\",\"digest\":\"sha256:dec84a4fa216e59cba43e00ca3fbd5fa1fe5343f72daab7c09abf7f89e2f585b\",\"labels\":null,\"tags\":[\"1.2.0-linux\",\"1.2.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:28eb780ab00a512b20c96eff87da342cd8f6319080846352372f461211092c8a\",\"labels\":null,\"tags\":[\"1.3.0-linux\",\"1.3.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:702f5a160303e600ae1acd0db371740b2dc2804cdc23752dd1891760dd94eebe\",\"labels\":null,\"tags\":[\"1.4.0-linux\",\"1.4.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:3071c930f2851b07e76e55f49218a50a4f22a1d81e0ae1036882be2c29048ca3\",\"labels\":null,\"tags\":[\"1.4.1-linux\",\"linux\",\"1.4.1\",\"latest\"]}],\"v_tags\":null},\"registry\":null,\"extended_info\":null,\"deleted\":false,\"is_delete_tag\":false,\"override\":false}\", \"dst_resource\":\"{\"type\":\"artifact\",\"metadata\":{\"repository\":{\"name\":\"harbor0/nats\",\"metadata\":{\"auto_scan\":\"true\",\"enable_content_trust\":\"false\",\"prevent_vul\":\"false\",\"public\":\"false\",\"retention_id\":\"2\",\"reuse_sys_cve_allowlist\":\"true\",\"severity\":\"low\"}},\"artifacts\":[{\"type\":\"IMAGE\",\"digest\":\"sha256:dec84a4fa216e59cba43e00ca3fbd5fa1fe5343f72daab7c09abf7f89e2f585b\",\"labels\":null,\"tags\":[\"1.2.0-linux\",\"1.2.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:28eb780ab00a512b20c96eff87da342cd8f6319080846352372f461211092c8a\",\"labels\":null,\"tags\":[\"1.3.0-linux\",\"1.3.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:702f5a160303e600ae1acd0db371740b2dc2804cdc23752dd1891760dd94eebe\",\"labels\":null,\"tags\":[\"1.4.0-linux\",\"1.4.0\"]},{\"type\":\"IMAGE\",\"digest\":\"sha256:3071c930f2851b07e76e55f49218a50a4f22a1d81e0ae1036882be2c29048ca3\",\"labels\":null,\"tags\":[\"1.4.1-linux\",\"linux\",\"1.4.1\",\"latest\"]}],\"v_tags\":null},\"registry\":null,\"extended_info\":null,\"deleted\":false,\"is_delete_tag\":false,\"override\":true}\", \"operation\":\"copy",
      "start_time": "2021-02-06T08:01:06.04266Z",
      "status": "Succeed"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

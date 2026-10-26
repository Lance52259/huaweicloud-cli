# ListCollectorChannels

This API is used to query the list of collection channels.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --connection_module_id
    optional    string    query    Associated module ID.
  --group_id
    optional    string    query    Group ID.
  --limit
    optional    integer    query    Number of records on each page.
  --offset
    optional    integer    query    Page number.
  --parser_id
    optional    string    query    Parser ID.
  --sort_dir
    optional    string    query    **Definition**
    Directory sorting.
    - **asc**: ascending order
    - **desc**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **asc**
    - **desc**
    
    **Default Value**
    N/A
  --sort_key
    optional    string    query    Sorting field.
  --title
    optional    string    query    Related title.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorChannels/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorChannels/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "connection_module_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "parser_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "title": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorChannels/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].action
    string    **Definition**
    Node running status monitoring.
    - **START**: started
    - **STOP**: stopped
    - **REMOVE**: removed
    - **RESTART**: restarted
    - **REFRESH**: refreshed
    - **INSTALL**: being installed
    
    **Constraints**
    N/A
    **Range**
    - **START**
    - **STOP**
    - **REMOVE**
    - **RESTART**
    - **REFRESH**
    - **INSTALL**
    
    **Default Value**
    N/A
  records.[N].channel_id
    string    UUID
  records.[N].config_status
    string    **Definition**
    Configuration status of the collection channel.
    - **OK**: Completed
    - **CHANGE**: changed
    
    **Constraints**
    N/A
    **Range**
    - **OK**
    - **CHANGE**
    
    **Default Value**
    N/A
  records.[N].create_by
    string    IAM user ID.
  records.[N].create_by_user
    string    IAM username.
  records.[N].description
    string    Description.
  records.[N].error_type
    string    **Definition**
    Collection channel failure type.
    - **SUCCESS**: successful
    - **FILE_UPLOAD_ERROR**: The file upload failed.
    - **FILE_COPY_ERROR**: The file copy failed.
    - **FILE_ZIP_ERROR**: The file compression failed.
    - **SALT_EXECUTE_ERROR**: The Salt execution failed.
    
    **Constraints**
    N/A
    **Range**
    - **SUCCESS**
    - **FILE_UPLOAD_ERROR**
    - **FILE_COPY_ERROR**
    - **FILE_ZIP_ERROR**
    - **SALT_EXECUTE_ERROR**
    
    **Default Value**
    N/A
  records.[N].health_status
    string    **Definition**
    Monitoring status of the collection channel.
    - **SUCCESS_PART**: partially running
    - **SUCCESS_ALL**: all running
    - **SUCCESS_NO**: not running
    
    **Constraints**
    N/A
    **Range**
    - **SUCCESS_PART**
    - **SUCCESS_ALL**
    - **SUCCESS_NO**
    
    **Default Value**
    N/A
  records.[N].input_id
    string    UUID
  records.[N].input_name
    string    Tenant name.
  records.[N].install_status
    string    **Definition**
    Collection channel delivery.
    - **READY**: waiting for delivery
    - **ALL_SUCCESS**: all successful
    - **PARTIAL_SUCCESS**: partially successful
    - **EXCEPTION**: exception
    
    **Constraints**
    N/A
    **Range**
    - **READY**
    - **ALL_SUCCESS**
    - **PARTIAL_SUCCESS**
    - **EXCEPTION**
    
    **Default Value**
    N/A
  records.[N].install_time
    integer    Millisecond timestamp.
  records.[N].node_refer_count
    integer    Number of associated nodes.
  records.[N].operation_status
    string    **Definition**
    Deployment progress of the collection channel.
    - **READY**: pending deployment
    - **START**: deployment started
    - **SUCCESS**: deployment succeeded
    - **FAIL**: deployment failed
    
    **Constraints**
    N/A
    **Range**
    - **READY**
    - **START**
    - **SUCCESS**
    - **FAIL**
    
    **Default Value**
    N/A
  records.[N].output_id
    string    UUID
  records.[N].output_name
    string    Tenant name.
  records.[N].parser_id
    string    UUID
  records.[N].parser_name
    string    Tenant name.
  records.[N].read_write.accept_count
    integer    Numerical value.
  records.[N].read_write.accept_rate
    integer    Numerical value.
  records.[N].read_write.channel_id
    string    UUID
  records.[N].read_write.channel_instance_count
    integer    Number of collection channel instances.
  records.[N].read_write.heart_beat
    string    **Definition**
    Whether the node can successfully receive the heartbeat signal.
    - **ONLINE**: It is online.
    - **OFFLINE**: It is offline.
    
    **Constraints**
    N/A
    **Range**
    - **ONLINE**
    - **OFFLINE**
    
    **Default Value**
    N/A
  records.[N].read_write.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  records.[N].read_write.latest_transmission_time
    string    Last transmission time.
  records.[N].read_write.minion_id
    string    UUID
  records.[N].read_write.send_count
    integer    Numerical value.
  records.[N].read_write.send_rate
    integer    Numerical value.
  records.[N].title
    string    Related title.
  records.[N].update_time
    integer    Millisecond timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 11,
  "records": [
    {
      "action": "REMOVE",
      "channel_id": "dc15b7fa-6dd0-4f12-8e35-4146d129a2c6",
      "config_status": "OK",
      "create_by": "w3_sec_ops_02:w3_ops:y*****54",
      "create_by_user": "w3_sso_secmaster_ops_02",
      "description": "",
      "error_type": "SUCCESS",
      "health_status": "SUCCESS_ALL",
      "input_id": "ccec32f9-bcb1-4f9c-91c6-09a3cb73d036",
      "input_name": "udp-test",
      "install_status": "READY",
      "install_time": 0,
      "node_refer_count": 1,
      "operation_status": "START",
      "output_id": "4e1f7633-4444-461e-ac5a-51a78e2d8f5e",
      "output_name": "tianjingle",
      "parser_id": "a009aa99-3521-4ec0-8827-811e277515b1",
      "parser_name": "quick",
      "read_write": {
        "accept_count": 0,
        "accept_rate": 0,
        "channel_instance_count": 0,
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "send_count": 0,
        "send_rate": 0
      },
      "title": "test02",
      "update_time": 1761202170896
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

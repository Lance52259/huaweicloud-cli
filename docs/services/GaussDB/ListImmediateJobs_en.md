# ListImmediateJobs

This API is used to obtain the instant tasks.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/immediate-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --end_time
    optional    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, **+0100** is displayed.
  --job_id
    optional    string    query    Task ID.
  --job_name
    optional    string    query    Task name. Value:
    - **CreateGaussDBforMySQLInstance**: Creating a DB instance
    - **RestoreGaussDBforMySQLNewInstance**: Restoring data to a new DB instance
    - **AddGaussDBforMySQLNodes**: Adding nodes
    - **DeleteGaussDBforMySQLNode**: Deleting nodes
    - **RebootGaussDBforMySQLInstance**: Rebooting a DB instance
    - **ModifyGaussDBforMySQLPort**: Changing a database port
    - **ModifyGaussDBforMySQLSecurityGroup**: Changing a security group
    - **ResizeGaussDBforMySQLFlavor**: Changing instance specifications
    - **SwitchoverGaussDBforMySQLMasterNode**: Promoting a read replica to primary
    - **GaussDBforMySQLBindEIP**: Binding an EIP
    - **GaussDBforMySQLUnbindEIP**: Unbinding an EIP
    - **RenameGaussDBforMySQLInstance**: Changing a DB instance name
    - **DeleteGaussDBforMySQLInstance**: Deleting a DB instance
    - **UpgradeGaussDBforMySQLDatabaseVersion**: Upgrading an instance version
    - **EnlargeGaussDBforMySQLProxy**: Adding nodes to a proxy instance
    - **OpenGaussDBforMySQLProxy**: Enabling database proxy
    - **CloseGaussDBforMySQLProxy**: Disabling database proxy
    - **GaussdbforMySQLModifyProxyIp**: Changing the IP address of a proxy instance
    - **ScaleGaussDBforMySQLProxy**: Changing the node specifications of a proxy instance
    - **GaussDBforMySQLModifyInstanceMetricExtend**: Enabling or disabling Monitoring by Seconds
    - **GaussDBforMySQLModifyInstanceDataVip**: Changing the private IP address
    - **GaussDBforMySQLSwitchSSL**: Enabling or disabling SSL
    - **GaussDBforMySQLModifyProxyConsist**: Changing the proxy consistency
    - **GaussDBforMySQLModifyProxyWeight**: Changing the read weights of nodes
  --limit
    optional    string    query    Number of query records. Value: **10** (default value), **20**, or ** 50**
  --offset
    optional    string    query    Index offset. The query starts from the first piece of data. The default value is **1**. The value must be a number and cannot be a negative number.
  --start_time
    optional    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, **+0100** is displayed.
  --status
    optional    string    query    Task execution status.
    Value:
    - **Running**: The task is being executed.
    - **Completed**: The task is successfully executed.
    -**Failed**: The task failed to be executed.
    - **Pending**: The task is not executed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ListImmediateJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ListImmediateJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "job_id": "value",
    "job_name": "value",
    "limit": "value",
    "offset": "value",
    "start_time": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ListImmediateJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobs.[N].instance_id
    string    Instance ID.
  jobs.[N].instance_name
    string    Instance name.
  jobs.[N].instance_status
    string    Instance status.
    Value:
    - **createfail**: The instance failed to be created.
    - **creating**: The instance is being created.
    - **normal**: The instance is running properly.
    - **abnormal**: The instance is abnormal.
    - **deleted**: The instance has been deleted.
  jobs.[N].job_id
    string    Task ID.
  jobs.[N].order_id
    string    Order ID.
  jobs.[N].job_name
    string    Task name. Value:
    - **CreateGaussDBforMySQLInstance**: Creating a DB instance
    - **RestoreGaussDBforMySQLNewInstance**: Restoring data to a new DB instance
    - **AddGaussDBforMySQLNodes**: Adding nodes
    - **DeleteGaussDBforMySQLNode**: Deleting nodes
    - **RebootGaussDBforMySQLInstance**: Rebooting a DB instance
    - **ModifyGaussDBforMySQLPort**: Changing a database port
    - **ModifyGaussDBforMySQLSecurityGroup**: Changing a security group
    - **ResizeGaussDBforMySQLFlavor**: Changing instance specifications
    - **SwitchoverGaussDBforMySQLMasterNode**: Promoting a read replica to primary
    - **GaussDBforMySQLBindEIP**: Binding an EIP
    - **GaussDBforMySQLUnbindEIP**: Unbinding an EIP
    - **RenameGaussDBforMySQLInstance**: Changing a DB instance name
    - **DeleteGaussDBforMySQLInstance**: Deleting a DB instance
    - **UpgradeGaussDBforMySQLDatabaseVersion**: Upgrading an instance version
    - **EnlargeGaussDBforMySQLProxy**: Adding nodes to a proxy instance
    - **OpenGaussDBforMySQLProxy**: Enabling database proxy
    - **CloseGaussDBforMySQLProxy**: Disabling database proxy
    - **GaussdbforMySQLModifyProxyIp**: Changing the IP address of a proxy instance
    - **ScaleGaussDBforMySQLProxy**: Changing the node specifications of a proxy instance
    - **GaussDBforMySQLModifyInstanceMetricExtend**: Enabling or disabling Monitoring by Seconds
    - **GaussDBforMySQLModifyInstanceDataVip**: Changing the private IP address
    - **GaussDBforMySQLSwitchSSL**: Enabling or disabling SSL
    - **GaussDBforMySQLModifyProxyConsist**: Changing the proxy consistency
    - **GaussDBforMySQLModifyProxyWeight**: Changing the read weights of nodes
  jobs.[N].status
    string    Task execution status.
    Value:
    - **Pending**: The task is delayed and not executed.
    - **Running**: The task is being executed.
    - **Completed**: The task is successfully executed.
    -**Failed**: The task failed to be executed.
  jobs.[N].process
    string    Task progress.
  jobs.[N].created_time
    string    Task creation time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, **+0100** is displayed.
  jobs.[N].ended_time
    string    Task end time in the "yyyy-mm-ddThh:mm:ssZ" format. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, if the time zone offset is one hour, **+0100** is displayed.
  jobs.[N].fail_reason
    string    Task failure cause.
  jobs.[N].show_detail
    boolean    **Definition**
    
    Whether task details can be obtained through the API [Querying Details About an Asynchronous Task](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowTaskDetails.html).
    
    **Range**
    
    - **true**: yes
    - **false**: no
  jobs.[N].extend_fields.{*}
    object    **Definition**：
    
    Task extension field, default is null.
  total_count
    integer    Total number of tasks.
  action_names.[N]
    array<string>    **Definition**
    
    Task names that can be filtered.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_names": [
    "CreateGaussDBforMySQLInstance",
    "RestoreGaussDBforMySQLNewInstance",
    "AddGaussDBforMySQLNodes"
  ],
  "jobs": [
    {
      "created_time": "2018-08-06T10:41:14+0000",
      "ended_time": "2018-08-06T12:41:14+0000",
      "fail_reason": "Single task exception.",
      "instance_id": "ede953923f06448d9be8686ef0c1378ein07",
      "instance_name": "gauss-1234",
      "instance_status": "deleted",
      "job_id": "7155730b-a60b-4dc0-9f89-3f55897f29d6",
      "job_name": "CloseGaussDBforMySQLProxy",
      "order_id": "",
      "process": "",
      "show_detail": false,
      "status": "Completed"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

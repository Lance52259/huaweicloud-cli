# GetScriptJobInfo

Query Execution: Basic Information
Execution Type, Execution Name, Creator, Creation Time, End Time, Execution Status, and Label (script ID, script name, script execution parameter, execution user, timeout duration, and success rate threshold)

different keys in the consumption tag of different task types.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/script/orders/{{execute_uuid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --execute_uuid
    required    string    path    Execution ID of a script service ticket, which is obtained from the response bodies of executeJobScript and ListJobScriptOrders.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC GetScriptJobInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC GetScriptJobInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC GetScriptJobInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.execute_uuid
    string    Execution UUID
  data.gmt_created
    integer    Execution creation time
  data.gmt_finished
    integer    Execution completion time
  data.execute_costs
    integer    Execution duration, in seconds
  data.creator
    string    Creator
  data.status
    string    Status
  data.properties.script_uuid
    string    Script UUID.
  data.properties.script_name
    string    Script
  data.properties.script_version_uuid
    integer    Script version UUID.
  data.properties.script_version_name
    string    Script Version Name
  data.properties.current_execute_batch_index
    integer    Index of the current execution batch.
  data.properties.execute_param.resourceful
    boolean    This parameter is deprecated and does not take effect.
  data.properties.execute_param.timeout
    integer    Timeout interval, in seconds. The value range is to be determined. The value is greater than 5 and less than 1800.
  data.properties.execute_param.success_rate
    number    Success rate. The value can contain one decimal place.
  data.properties.execute_param.execute_user
    string    User who executes the script. The script must be executed by user root.
  data.properties.execute_param.script_params.[N].param_name
    string    Name of a script input parameter. The parameter name must be unique in the same script.
  data.properties.execute_param.script_params.[N].param_value
    string    Value of the script input parameter, which is mandatory by default. If there is a reference parameter (param_refer is not empty), the parameter can be empty.
    1.The parameter length ranges from 1 to 4096 characters.
    2.The value can contain uppercase letters, lowercase letters, digits, and special characters (_-/.* ?:", =+@#\[{]}).
    3.Continuous '.' is not allowed.
  data.properties.execute_param.script_params.[N].param_order
    integer    This parameter is deprecated and does not take effect.
  data.properties.execute_param.script_params.[N].param_refer.refer_type
    string    Parameter reference type: PARAM_STORE
  data.properties.execute_param.script_params.[N].param_refer.param_id
    string    Unique primary key ID of the referenced parameter.
  data.properties.execute_param.script_params.[N].param_refer.param_version
    string    Version number of the referenced parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "creator": "xxxxxxxxxxxcontainer1",
    "execute_costs": 311282,
    "execute_uuid": "SCT2023102211473xxxxxxxxxx",
    "gmt_created": 1697946452186,
    "gmt_finished": 1697946763469,
    "properties": {
      "current_execute_batch_index": 1,
      "execute_param": {
        "execute_user": "root",
        "resourceful": true,
        "script_params": [],
        "success_rate": 100,
        "timeout": 300
      },
      "script_name": "xjptxxxxxxxx",
      "script_source": "CUSTOM_SCRIPT",
      "script_uuid": "SC2023101717xxxxxxxxxxxxx"
    },
    "status": "CANCELED"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

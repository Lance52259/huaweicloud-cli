# ExecutePublicScript

Executing Common Scripts.
Script input parameters, timeout interval, execution user, and resource restriction
A maximum of 20 input parameters are supported.
A maximum of 200 hosts can be delivered at a time.
The maximum number of hosts in a batch is 10.
The maximum number of batches is 20.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/job/public-scripts/{{script_uuid}}`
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
  --script_uuid
    required    string    path    Common script UUID
  --execute_batches.[N].batch_index
    required    integer    body    Batch index. The value starts from 1 and is not verified. The value is the maximum value.
  --execute_batches.[N].rotation_strategy
    required    string    body    Policy for determining whether to pause or continue an execution
  --execute_batches.[N].target_instances.[N].region_id
    required    string    body    Region to which the server belongs
  --execute_batches.[N].target_instances.[N].resource_id
    required    string    body    ECS ID
  --execute_param.execute_user
    required    string    body    User who executes the script. The script must be executed by user root.
  --execute_param.success_rate
    required    number    body    Success rate. The value can contain one decimal place.
  --execute_param.timeout
    required    integer    body    Timeout interval, in seconds. The value range is to be determined. The value is greater than 5 and less than 1800.
  --execute_batches.[N].target_instances.[N].agent_sn
    optional    string    body    This parameter is deprecated and does not take effect.
  --execute_batches.[N].target_instances.[N].custom_attributes.[N].key
    optional    string    body    User-defined attribute key
  --execute_batches.[N].target_instances.[N].custom_attributes.[N].value
    optional    string    body    Indicates the value of a customized attribute.
  --execute_batches.[N].target_instances.[N].project_id
    optional    string    body    This parameter is deprecated and does not take effect.
  --execute_batches.[N].target_instances.[N].provider
    optional    string    body    Resource provider: ECS. If this parameter is not specified, the default value is ECS. Ensure that the provider of each instance is the same. Expanding CCEs in the future
  --execute_batches.[N].target_instances.[N].type
    optional    string    body    Indicates the resource type of the resource provider. If this parameter is not transferred, the default value CLOUDSERVER is used.
    CLOUDSERVER: indicates the CloudServer type.
    Constraints:
    - Cross-type support is not allowed.
  --execute_param.resourceful
    optional    boolean    body    This parameter is deprecated and does not take effect.
  --execute_param.script_params.[N].param_name
    optional    string    body    Name of a script input parameter. The parameter name must be unique in the same script.
  --execute_param.script_params.[N].param_order
    optional    integer    body    This parameter is deprecated and does not take effect.
  --execute_param.script_params.[N].param_refer.param_id
    optional    string    body    Unique primary key ID of the referenced parameter.
  --execute_param.script_params.[N].param_refer.param_version
    optional    string    body    Version number of the referenced parameter.
  --execute_param.script_params.[N].param_refer.refer_type
    optional    string    body    Parameter reference type: PARAM_STORE
  --execute_param.script_params.[N].param_value
    optional    string    body    Value of the script input parameter, which is mandatory by default. If there is a reference parameter (param_refer is not empty), the parameter can be empty.
    1.The parameter length ranges from 1 to 4096 characters.
    2.The value can contain uppercase letters, lowercase letters, digits, and special characters (_-/.* ?:", =+@#\[{]}).
    3.Continuous '.' is not allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ExecutePublicScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ExecutePublicScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "execute_batches": [
      {
        "batch_index": 1,
        "rotation_strategy": "PAUSE",
        "target_instances": [
          {
            "agent_sn": "7aec98ca0edd45bc8145005c1892cb3a",
            "custom_attributes": [
              {
                "key": "1kkkkkk",
                "value": "1lhkjh"
              }
            ],
            "project_id": "1076d5e8a93f4fd383ad8b40498fcf7d",
            "provider": "string",
            "region_id": "cn-north-a",
            "resource_id": "66006c8e-dc6b-45bb-a65b-6f8a3700392f",
            "type": "CLOUDSERVER"
          }
        ]
      }
    ],
    "execute_param": {
      "execute_user": "root",
      "resourceful": true,
      "script_params": [
        {
          "param_name": "value",
          "param_order": 0,
          "param_refer": {
            "param_id": "LOW",
            "param_version": "v1.0.0",
            "refer_type": "string"
          },
          "param_value": "test"
        }
      ],
      "success_rate": 100,
      "timeout": 30
    }
  },
  "path": {
    "script_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ExecutePublicScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Common script execution result: execute_uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SCT2023083109562601af694bf"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

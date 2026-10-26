# ModifyAutoEnlargePolicy

This API is used to modify a storage autoscaling policy.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-enlarge-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --limit_volume_size
    optional    integer    body    **Definition**:
    Maximum storage that can be automatically scaled to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --step_percent
    optional    integer    body    **Definition**:
    Scaling step when the storage is scaled by percentage.
    **Constraints**:
    The value cannot be less than 1.
    **Range**:
    N/A
    **Default Value**:
    20。
  --step_size
    optional    integer    body    **Definition**:
    Scaling step when the storage is scaled by fixed size.
    **Constraints**:
    Multiple of 40
    **Range**:
    N/A
    **Default Value**:
    40。
  --switch_option
    optional    boolean    body    **Definition**:
    Whether to enable or disable storage autoscaling.
    **Constraints**:
    N/A
    **Range**:
    - true
    - false
    
    **Default Value**:
    N/A
  --trigger_available_percent
    optional    integer    body    **Definition**:
    Percentage of available storage. The storage will be automatically scaled up if the available storage drops to or below the value of this parameter.
    **Constraints**:
    N/A
    **Range**:
    0-100。
    **Default Value**:
    20。
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit_volume_size": 1,
    "step_percent": 1,
    "step_size": 1,
    "switch_option": true,
    "trigger_available_percent": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ModifyAutoEnlargePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

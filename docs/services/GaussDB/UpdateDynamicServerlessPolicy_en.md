# UpdateDynamicServerlessPolicy

This API is used to configure a dynamic serverless compute policy for an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/serverless/dynamic-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --max_vcpus
    required    string    body    **Definition**
    
    Maximum dynamic serverless compute.
    
    **Range**
    
    The value range can be obtained from the API [Querying a Dynamic Serverless Compute Policy](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowDynamicServerlessPolicy.html). The value must be no less than **min_vcpus**.
  --min_vcpus
    required    string    body    **Definition**
    
    Minimum dynamic serverless compute.
    
    **Range**
    
    The value range can be obtained from the API [Querying a Dynamic Serverless Compute Policy](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowDynamicServerlessPolicy.html). The value must be no greater than **max_vcpus**.
  --need_update_nodes_compute_ability
    optional    boolean    body    **Definition**
    
    Whether to synchronize the current compute of nodes below the minimum compute to the minimum compute when you change the compute range.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **true**: The node compute is synchronized.
    - **false**: The node compute is not synchronized.
    
    **Default Value**
    
    false
```

## Examples

1. Run `hcloud GaussDB UpdateDynamicServerlessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateDynamicServerlessPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "max_vcpus": "value",
    "min_vcpus": "value",
    "need_update_nodes_compute_ability": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateDynamicServerlessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    
    ID of the task for configuring dynamic serverless.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

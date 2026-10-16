# ShowDynamicServerlessPolicy

This API is used to query the dynamic serverless compute policy of an instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/dynamic-policy`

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
```

## Examples

```bash
hcloud GaussDB ShowDynamicServerlessPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current_vcpus
    string    **Definition**
    
    Current dynamic serverless compute.
    
    **Range**
    
    The value must be within the range of **available_vcpus**. It must be no less than **min_vcpus** and no greater than **max_vcpus**. If dynamic serverless is not enabled, the value is **null**.
  min_vcpus
    string    **Definition**
    
    Minimum dynamic serverless compute.
    
    **Range**
    
    The value must be within the range of **available_vcpus**. It must be no greater than **max_vcpus**. If dynamic serverless is not enabled, the value is **null**.
  max_vcpus
    string    **Definition**
    
    Maximum dynamic serverless compute.
    
    **Range**
    
    The value must be within the range of **available_vcpus**. It must be no less than **min_vcpus**. If dynamic serverless is not enabled, the value is **null**.
  available_vcpus.[N]
    array<string>    **Definition**
    
    List of available dynamic serverless compute options. This list is empty for instances that do not support dynamic serverless.
    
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

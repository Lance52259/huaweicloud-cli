# BatchChangeInstanceSpecification

This API is used to change instance specifications in batches.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/batch/flavor`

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
  --instance_ids.[N]
    required    array<string>    body    **Definition**
    
    IDs of the instances whose specifications are to be changed in batches.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    Each instance ID contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --spec_code
    required    string    body    **Definition**
    
    Specification code.
    
    To obtain this value, see the response parameter **spec_code** in [Querying Database Specifications](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --is_auto_pay
    optional    string    body    **Definition**
    
    Whether the order will be automatically paid when the specifications of yearly/monthly instances are changed in batches.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
    
    **Default Value**
    
    true
```

## Examples

1. Run `hcloud GaussDB BatchChangeInstanceSpecification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB BatchChangeInstanceSpecification --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "is_auto_pay": "value",
    "spec_code": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB BatchChangeInstanceSpecification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_ids.[N]
    array<string>    **Definition**
    
    IDs of the tasks for batch changing instance specifications. This parameter is only returned for pay-per-use instances.
    
    **Range**
    
    N/A
  order_ids.[N]
    array<string>    **Definition**
    
    IDs of the orders for batch changing instance specifications. This parameter is only returned for yearly/monthly instances.
    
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

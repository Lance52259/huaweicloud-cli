# ListFeatureConfigs

This API is used to query the feature configurations of ELB of a tenant.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/feature/configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --feature
    optional    string    query    **Definition**: Specifies the feature name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ListFeatureConfigs/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configs.[N].id
    string    **Definition**: Specifies the configuration ID.
    
    **Range**: N/A
  configs.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: N/A
  configs.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: N/A
  configs.[N].service
    string    **Definition**: Specifies the service. The value is fixed at **ELB**.
    
    **Range**: N/A
  configs.[N].tenant_id
    string    **Definition**: Specifies the tenant ID, which has the same meaning as that of **project_id**.
    
    **Range**: N/A
  configs.[N].feature
    string    **Definition**: Specifies the feature name.
    
    **Range**: N/A
  configs.[N].switch
    boolean    **Definition**: Specifies whether to enable the feature configuration.
    
    **Range**:
    - **true**: Enable the feature configuration.
    - **false**: Disable the feature configuration.
  configs.[N].type
    string    **Definition**: Specifies the type (value field) of the feature configuration value.
    
    **Range**:
    - **VARCHAR**: string
    - **INT**: integer
    - **BOOL**: Boolean
    - **LIST**: list
  configs.[N].value
    string    **Definition**: Specifies the feature configuration value. For example, the value **true** or **false** indicates that the feature is enabled or disabled. The feature value of the quota is an integer, indicating that the quota is limited.
    
    **Range**: N/A
  configs.[N].description
    string    **Definition**: Specifies the feature configuration description.
    
    **Range**: N/A
  configs.[N].caller
    string    **Definition**: Specifies the configuration creator.
    
    **Range**: N/A
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configs": [
    {
      "caller": "unknown",
      "created_at": "2024-05-16T12:54:54Z",
      "description": "",
      "feature": "feature.gates.batch_create_v2_loadbalancers_amount",
      "id": "1911170d-27b0-4609-9ccd-f67fc3359092",
      "service": "ELB",
      "switch": true,
      "tenant_id": "0c1503d710984bad92306faea3654dfd",
      "type": "INT",
      "updated_at": "2024-05-16T12:54:54Z",
      "value": "10"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "1911170d-27b0-4609-9ccd-f67fc3359092"
  },
  "request_id": "7d7874c9-9296-4337-bd97-93d69619f38e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

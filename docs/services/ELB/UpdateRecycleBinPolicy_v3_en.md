# UpdateRecycleBinPolicy

This API is used to update the recycle bin policy. If recycle bin is not enabled, an error is reported.

- Service: ELB (ELB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/elb/recycle-bin/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --recycle_bin.policy.recycle_threshold_hour
    optional    integer    body    **Definition**: Specifies how old a deleted or unsubscribed load balancer has to be for it to be moved to the recycle bin. A load balancer can only be moved to the recycle bin if it has been there longer than the specified number of days in the policy.
    
    **Range**: N/A
  --recycle_bin.policy.retention_hour
    optional    integer    body    **Definition**: Specifies how long you want your load balancers to be kept in the recycle bin.
    
    **Range**: N/A
```

## Examples

```bash
hcloud ELB UpdateRecycleBinPolicy/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  recycle_bin.project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  recycle_bin.policy.recycle_threshold_hour
    integer    **Definition**: Specifies how old a deleted or unsubscribed load balancer has to be for it to be moved to the recycle bin. A load balancer can only be moved to the recycle bin if it has been there longer than the specified number of days in the policy.
    
    **Range**: N/A
  recycle_bin.policy.retention_hour
    integer    **Definition**: Specifies how long you want your load balancers to be kept in the recycle bin.
    
    **Range**: N/A
  recycle_bin.enable
    boolean    **Definition**: Specifies whether to enable recycle bin.
    
    **Range**:
    - **true**: Enable recycle bin.
    - **false**: Disable recycle bin.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "recycle_bin": {
    "enable": true,
    "policy": {
      "recycle_threshold_hour": 20,
      "retention_hour": 20
    },
    "project_id": "7b7705dce1e847b08b3b16dda67fec24"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

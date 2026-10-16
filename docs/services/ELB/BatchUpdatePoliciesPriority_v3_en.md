# BatchUpdatePoliciesPriority

This API is used to batch modify the priorities of forwarding policies.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/l7policies/batch-update-priority`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policies.[N].id
    optional    string    body    **Definition**: Specifies the ID of the forwarding policy to be updated.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policies.[N].priority
    optional    integer    body    **Definition**: Specifies the priority of the forwarding policy. A smaller value indicates a higher priority.
    
    **Constraints**:
    - The priority must be unique for forwarding policies of the same listener. 
    - This parameter takes effect only when **enhance_l7policy_enable** is set to **true**. If this parameter is passed and **enhance_l7policy_enable** is set to **false**, an error will be returned.
    - If **enhance_l7policy_enable** is set to **false**, forwarding policies are automatically prioritized based on the original policy sorting logic. The priorities of domain names are independent from each other. For the same domain name, the priorities are sorted in the order of exact match (**EQUAL_TO**), prefix match (**STARTS_WITH**), and regular expression match (**REGEX**). If the matching types are the same, the longer the path is, the higher the priority is. If a forwarding policy contains only a domain name without a path specified, the path is **/**, and prefix match is used by default.
    [- This parameter is unsupported for shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **Range**:
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority ranges from 0 to 10,000.
    - If **action** is set to other values, the priority ranges from 1 to 10,000.
    
    **Default value**:
    - If this parameter is not passed and **enhance_l7policy_enable** is set to **false**, the priority of the new forwarding policy is 1.
    - If **action** is set to **REDIRECT_TO_LISTENER**, the priority of the new forwarding policy is **0**.
    - If **action** is set to other values, the priority of the new forwarding policy will be a sum of 1 and the highest priority of existing forwarding policy in the same listener by default.
        - If there is no forwarding policy, the priority of a new forwarding policy will be 1 by default.
        - If the priority of an existing forwarding policy is the maximum value (10,000), the forwarding policy will fail to be created because the maximum value will be exceeded. In this case, specify a value or adjust the priorities of existing forwarding policies.
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
```

## Examples

```bash
hcloud ELB BatchUpdatePoliciesPriority/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Constraints**: N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "request_id": "e5c07525-1470-47b6-9b0c-567527a036aa"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

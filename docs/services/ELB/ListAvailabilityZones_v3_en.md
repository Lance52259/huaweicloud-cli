# ListAvailabilityZones

This API is used to query all available AZs when you create a load balancer.

Note the following when you create a load balancer:

+ One set of AZs is returned by default. When you create a dedicated load balancer, you can select one or more AZs only in this set.

+ If **loadbalancer_id** is specified, the set of AZs in the cluster where the load balancer resides is returned.

+ In special scenarios, dedicated load balancers must be created in specific AZs. In the returned one or more sets of AZs, you can select as many AZs as you want as long as the selected AZs are in the same set. For example, if two sets **[az1,az2]** and **[az2,az3]** are returned, you can select **az1** and **az2** or **az2** and **az3**, but cannot select **az1** and **az3**.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/availability-zones`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    optional    string    query    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --public_border_group
    optional    string    query    **Definition**: Specifies the public border group.
    
    **Constraints**: N/A
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ListAvailabilityZones/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  availability_zones.[N].[N].code
    string    **Definition**: Specifies the AZ code.
    
    **Range**: N/A
  availability_zones.[N].[N].state
    string    **Definition**: Specifies the AZ status.
    
    **Range**: **ACTIVE**.
  availability_zones.[N].[N].protocol.[N]
    array<string>    [**Definition**: Specifies the type of the flavors that are not sold out.
    
    **Range**: **L4** indicates network load balancers are not sold out. **L7** indicates application load balancers are not sold out.](tag:hws,hws_hk,hws_eu,otc,tlf,ct,sbc,g42,hk_g42,mix,hk_sbc,hws_ocb,dt)
    [**Definition**: Specifies the flavor type.
    
    **Range**: **L4** indicates network load balancers. **L7** indicates application load balancers.](tag:ctc,cmcc,ocb,tm,srg,fcs,fcs_dt,hcso,hcso_dt,hk_vdf)
  availability_zones.[N].[N].public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
  availability_zones.[N].[N].category
    integer    **Definition**: Specifies the AZ category code. This parameter is used to identify the type of an edge AZ.
    
    **Range**: 0 (central AZs), 21 (HomeZones AZs), and 41 (edge AZs)
  availability_zones.[N].[N].spec_code
    string    **Definition**: Specifies the code of the product in the edge AZ. The product code is used to query the price before purchasing a load balancer on the management console.
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zones": [
    [
      {
        "category": 0,
        "code": "az1",
        "protocol": [
          "L4",
          "L7"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 0,
        "code": "az2",
        "protocol": [
          "L4"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 0,
        "code": "az3",
        "protocol": [
          "L7"
        ],
        "public_border_group": "center",
        "spec_code": null,
        "state": "ACTIVE"
      },
      {
        "category": 21,
        "code": "homezone.az0",
        "protocol": [
          "L4"
        ],
        "public_border_group": "homezone.azg",
        "spec_code": null,
        "state": "ACTIVE"
      }
    ]
  ],
  "request_id": "0d799435-259e-459f-b2bc-0beee06f6a77"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

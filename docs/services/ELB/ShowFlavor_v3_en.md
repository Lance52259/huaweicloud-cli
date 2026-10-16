# ShowFlavor

This API is used to view the details of a flavor.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/flavors/{{flavor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    **Definition**: Specifies the flavor ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB ShowFlavor/v3 --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  flavor.id
    string    **Definition**: Specifies the flavor ID.
    
    **Range**: N/A
  flavor.info.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections per second. Unit: count
    
    **Range**: N/A
  flavor.info.cps
    integer    **Definition**: Specifies the number of new connections per second. Unit: count
    
    **Range**: N/A
  flavor.info.tls_connection
    integer    **Definition**: Specifies the maximum number of concurrent TLS connections per second. Unit: count
    
    **Range**: N/A
  flavor.info.tls_cps
    integer    **Definition**: Specifies the maximum number of new TLS connections per second. Unit: count
    
    **Range**: N/A
  flavor.info.qps
    integer    **Definition**: Specifies the number of queries per second (QPS). Unit: count. This parameter is available only for load balancers at Layer 7.
    
    **Range**: N/A
  flavor.info.bandwidth
    integer    **Definition**: Specifies the bandwidth, in kbit/s.
    
    **Range**: N/A
  flavor.info.lcu
    integer    **Definition**: Specifies the number of LCUs supported by the flavor. Unit: count
    
    **Range**: N/A
    
    > An LCU measures the dimensions on which a dedicated load balancer routes the traffic. A higher value indicates better performance.
  flavor.info.https_cps
    integer    **Definition**: Specifies the number of new HTTPS connections. This parameter is available only for load balancers at Layer 7. Unit: count
    
    **Range**: N/A
  flavor.name
    string    **Definition**: Specifies the flavor name.
    
    **Range**:
    
    [Network load balancers have the following flavors:
    - L4_flavor.elb.s1.small: small I
    - L4_flavor.elb.s2.small: small II
    - L4_flavor.elb.s1.medium: medium I
    - L4_flavor.elb.s2.medium: medium II
    - L4_flavor.elb.s1.large: large I
    - L4_flavor.elb.s2.large: Large II
    - L4_flavor.elb.pro.max: elastic flavor at Layer 4
    
    Application load balancers have the following flavors:
    - L7_flavor.elb.s1.small: small I
    - L7_flavor.elb.s2.small: small II
    - L7_flavor.elb.s1.medium: medium I
    - L7_flavor.elb.s2.medium: medium II
    - L7_flavor.elb.s1.large: large I
    - L7_flavor.elb.s2.large: Large II
    - L7_flavor.elb.s1.extra-large: extra-large I
    - L7_flavor.elb.s2.extra-large: extra-large II
    - L7_flavor.elb.pro.max: elastic flavor at Layer](tag:hws,hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
    
    [Network load balancers have the following flavors:
    - L4_flavor.elb.s1.small: small I
    - L4_flavor.elb.s2.small: small II
    - L4_flavor.elb.s1.medium: medium I
    - L4_flavor.elb.s2.medium: medium II
    - L4_flavor.elb.s1.large: large I
    - L4_flavor.elb.s2.large: Large II
    - L4_flavor.elb.pro.max: elastic flavor at Layer 4
    
    Application load balancers have the following flavors:
    - L7_flavor.elb.s1.small: small I
    - L7_flavor.elb.s2.small: small II
    - L7_flavor.elb.s1.medium: medium I
    - L7_flavor.elb.s2.medium: medium II
    - L7_flavor.elb.s1.large: large I
    - L7_flavor.elb.s2.large: Large II
    - L7_flavor.elb.pro.s1.small: elastic flavor (small I) This flavor is not supported. Please do not use it.
    - L7_flavor.elb.pro.s1.medium: elastic flavor (medium I) This flavor is not supported. Please do not use it.
    - L7_flavor.elb.pro.s1.large: elastic flavor (large I) This flavor is not supported. Please do not use it.
    - L7_flavor.elb.pro.max: elastic flavor at Layer 7](tag:dt,hcso_dt)
  flavor.shared
    boolean    **Definition**: Specifies whether the flavor is available to all users.
    
    **Range**:
    - **true** indicates that the flavor is available to all users.
    - **false** indicates that the flavor is available only to the current user.
  flavor.project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  flavor.type
    string    **Definition**: Specifies the flavor type.
    
    **Range**:
    + **L4** indicates a Layer 4 flavor and **L7** indicates a Layer 7 flavor.
    + **gwlb** indicates the flavor of a gateway load balancer.
    + **L4_elastic** indicates the minimum elastic flavor at Layer 4 and **L7_elastic** indicates the minimum elastic flavor at Layer 7. This parameter has been discarded. Please do not use it.
    + **L4_elastic_max** indicates the maximum elastic flavor at Layer 4, **gwlb_elastic_max** indicates the maximum gateway elastic flavor, and **L7_elastic_max** indicates the maximum elastic flavor at Layer 7.
  flavor.flavor_sold_out
    boolean    **Definition**: [Specifies whether the flavor is sold out.](tag:hws)[Specifies whether load balancers of this flavor cannot be purchased.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **Range**:
    - **true**: [Load balancers of this flavor are sold out and cannot be purchased.](tag:hws)
    - **false**: [Load balancers of this flavor are not sold out and can be purchased.](tag:hws)
  flavor.public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
  flavor.category
    integer    **Definition**: Specifies the AZ category code. This parameter is used to identify the type of an edge AZ.
    
    **Range**: 0 (central AZs), 21 (HomeZones AZs), and 41 (edge AZs)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavor": {
    "category": 0,
    "flavor_sold_out": false,
    "id": "3588b525-63ed-4b8f-8a03-6aaa9ad1c36a",
    "info": {
      "bandwidth": 10000000,
      "connection": 8000000,
      "cps": 80000,
      "lcu": 100,
      "qps": 160000
    },
    "name": "L7_flavor.slb.s2.large",
    "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
    "public_border_group": "center",
    "shared": true,
    "type": "L7"
  },
  "request_id": "3b9fb516-b7bb-4760-9128-4a23dd36ae10"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

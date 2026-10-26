# ListFlavors

This API is used to query all available load balancer flavors in a specific region. You can specify these Layer 4 or Layer 7 flavors when creating a dedicated load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    optional    array<integer>    query    **Definition**: Specifies the AZ category code. This parameter is used to identify the type of an edge AZ.
    Multiple categories can be used for query in the format of *category=xxx&category=xxx*.
    
    **Constraints**: N/A
    
    **Range**: 0 (central AZs), 21 (HomeZones AZs), and 41 (edge AZs)
    
    **Default value**: N/A
  --flavor_sold_out
    optional    boolean    query    [Specifies whether load balancers of this flavor are sold out.
    + **true** indicates load balancers of this flavor are sold out.
    + **false** indicates load balancers of this flavor are not sold out.](tag:hws)
    
    [Specifies whether load balancers of this flavor are unavailable.
    
    **Constraints**: N/A
    
    + **true** indicates load balancers of this flavor are unavailable.
    + **false** indicates load balancers of this flavor are available.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the flavor ID.
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --list_all
    optional    boolean    query    **Definition**: Whether to query all the maximum elastic flavors of a specific user.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: All the maximum elastic flavors defined by **l4_elastic_max** and **l7_elastic_max** are returned.
    - **false**: Only the largest elastic flavors will be returned. For Layer 4 load balancers, the flavor with highest **cps** value is returned. If the **cps** values are the same, the flavor with highest **bandwidth** value is returned. For Layer 7 load balancers, the flavor with highest **https_cps** value is returned. If the **https_cps** values are the same, the flavor with highest **qps** value is returned.
    
    **Default value**: N/A
  --loadbalancer_type
    optional    array<string>    query    **Definition**: Specifies the load balancer type.
    
    **Constraints**: N/A
    
    **Range**:
    - **gateway**: gateway load balancers
    - **null**: other types of load balancers
    
    **Default value**: N/A
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the flavor name.
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --public_border_group
    optional    array<string>    query    **Definition**: Specifies the public border group.
    Multiple public border groups can be queried in the format of *public_border_group=xxx&public_border_group=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    **Default value**: N/A
  --shared
    optional    boolean    query    **Definition**: Specifies whether to query the flavors available to all users.
    
    **Constraints**: N/A
    
    **Range**:
    + **true**: Query the flavors available to all users.
    + **false**: Query the flavors only available to the current user.
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the flavor type.
    Multiple types can be used for query in the format of *type=xxx&type=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    + **L4** indicates a Layer 4 flavor and **L7** indicates a Layer 7 flavor.
    + **gwlb** indicates the flavor of a gateway load balancer.
    + **L4_elastic** indicates the minimum elastic flavor at Layer 4 and **L7_elastic** indicates the minimum elastic flavor at Layer 7. 
    + **L4_elastic_max** indicates the maximum elastic flavor at Layer 4, **gwlb_elastic_max** indicates the maximum gateway elastic flavor, and **L7_elastic_max** indicates the maximum elastic flavor at Layer 7.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListFlavors/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListFlavors/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": [
      "value1"
    ],
    "flavor_sold_out": true,
    "id": [
      "value1"
    ],
    "limit": 1,
    "list_all": true,
    "loadbalancer_type": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "public_border_group": [
      "value1"
    ],
    "shared": true,
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListFlavors/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  flavors.[N].id
    string    **Definition**: Specifies the flavor ID.
    
    **Range**: N/A
  flavors.[N].info.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections per second. Unit: count
    
    **Range**: N/A
  flavors.[N].info.cps
    integer    **Definition**: Specifies the number of new connections per second. Unit: count
    
    **Range**: N/A
  flavors.[N].info.tls_connection
    integer    **Definition**: Specifies the maximum number of concurrent TLS connections per second. Unit: count
    
    **Range**: N/A
  flavors.[N].info.tls_cps
    integer    **Definition**: Specifies the maximum number of new TLS connections per second. Unit: count
    
    **Range**: N/A
  flavors.[N].info.qps
    integer    **Definition**: Specifies the number of queries per second (QPS). Unit: count. This parameter is available only for load balancers at Layer 7.
    
    **Range**: N/A
  flavors.[N].info.bandwidth
    integer    **Definition**: Specifies the bandwidth, in kbit/s.
    
    **Range**: N/A
  flavors.[N].info.lcu
    integer    **Definition**: Specifies the number of LCUs supported by the flavor. Unit: count
    
    **Range**: N/A
    
    > An LCU measures the dimensions on which a dedicated load balancer routes the traffic. A higher value indicates better performance.
  flavors.[N].info.https_cps
    integer    **Definition**: Specifies the number of new HTTPS connections. This parameter is available only for load balancers at Layer 7. Unit: count
    
    **Range**: N/A
  flavors.[N].name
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
  flavors.[N].shared
    boolean    **Definition**: Specifies whether the flavor is available to all users.
    
    **Range**:
    - **true** indicates that the flavor is available to all users.
    - **false** indicates that the flavor is available only to the current user.
  flavors.[N].project_id
    string    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
  flavors.[N].type
    string    **Definition**: Specifies the flavor type.
    
    **Range**:
    + **L4** indicates a Layer 4 flavor and **L7** indicates a Layer 7 flavor.
    + **gwlb** indicates the flavor of a gateway load balancer.
    + **L4_elastic** indicates the minimum elastic flavor at Layer 4 and **L7_elastic** indicates the minimum elastic flavor at Layer 7. This parameter has been discarded. Please do not use it.
    + **L4_elastic_max** indicates the maximum elastic flavor at Layer 4, **gwlb_elastic_max** indicates the maximum gateway elastic flavor, and **L7_elastic_max** indicates the maximum elastic flavor at Layer 7.
  flavors.[N].flavor_sold_out
    boolean    **Definition**: [Specifies whether the flavor is sold out.](tag:hws)[Specifies whether load balancers of this flavor cannot be purchased.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,ct)
    
    **Range**:
    - **true**: [Load balancers of this flavor are sold out and cannot be purchased.](tag:hws)
    - **false**: [Load balancers of this flavor are not sold out and can be purchased.](tag:hws)
  flavors.[N].public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
  flavors.[N].category
    integer    **Definition**: Specifies the AZ category code. This parameter is used to identify the type of an edge AZ.
    
    **Range**: 0 (central AZs), 21 (HomeZones AZs), and 41 (edge AZs)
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
  "flavors": [
    {
      "category": 0,
      "flavor_sold_out": false,
      "id": "037418d4-8c9e-40b8-9e54-70ff4848fd82",
      "info": {
        "bandwidth": 50000,
        "connection": 200000,
        "cps": 2000,
        "https_cps": 200,
        "lcu": 10,
        "qps": 4000
      },
      "name": "L7_flavor.basic.elb.s1.small",
      "project_id": "060576798a80d5762fafc01a9b5eedc7",
      "public_border_group": "center",
      "shared": true,
      "type": "L7_basic"
    },
    {
      "category": 0,
      "flavor_sold_out": false,
      "id": "03925294-4ae2-4cdb-b912-cf171e782095",
      "info": {
        "bandwidth": 100000,
        "connection": 1000000,
        "cps": 20000,
        "lcu": 20
      },
      "name": "L4_flavor.elb.s2.small",
      "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
      "public_border_group": "center",
      "shared": true,
      "type": "L4"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "03925294-4ae2-4cdb-b912-cf171e782095",
    "previous_marker": "037418d4-8c9e-40b8-9e54-70ff4848fd82"
  },
  "request_id": "01e84c2750b7217e5903b3d3bc9a9fda"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

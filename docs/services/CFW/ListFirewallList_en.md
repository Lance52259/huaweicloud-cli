# ListFirewallList

This API is used to query a firewall list.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/firewalls/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    required    integer    body    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    body    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    Greater than or equal to 0.
    **Default Value**
    0
  --enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --key_word
    optional    string    body    **Definition**
    Query keyword, which can be a firewall ID or part of a firewall name. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    Tag key.
    **Constraints**
    N/A
  --tags.[N].values.[N]
    optional    array<string>    body    **Definition**
    Tag value list.
    **Constraints**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListFirewallList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListFirewallList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": "string",
    "key_word": "string",
    "limit": 0,
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListFirewallList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_support_eps
    boolean    **Definition**
    Whether enterprise projects are supported.
    **Range**
    - **true**: Yes
    - **false**: No
  has_ndr
    boolean    **Definition**
    Whether NDR is available. NDR is the original out-of-path firewall and is no longer sold.
    **Range**
    - **true**: Yes
    - **false**: No
  is_support_postpaid
    boolean    **Definition**
    Whether pay-per-use billing is supported.
    **Range**
    - **true**: Yes
    - **false**: No
  is_support_basic_version
    boolean    **Definition**
    Whether the basic edition is supported.
    **Range**
    - **true**: Yes
    - **false**: No
  is_support_buy_professional
    boolean    **Definition**
    Whether the professional edition ECSs can be purchased.
    **Range**
    - **true**: Yes
    - **false**: No
  data.limit
    integer    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1-1024
  data.offset
    integer    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    Greater than or equal to 0.
  data.project_id
    string    **Definition**
    Tenant project ID.
    **Constraints**
    N/A
  data.total
    integer    **Definition**
    Total number of firewalls.
    **Constraints**
    N/A
  data.records.[N].fw_instance_id
    string    **Definition**
    Firewall instance ID, which is automatically generated by the system after a CFW instance is created.
    **Constraints**
    N/A
  data.records.[N].resource_id
    string    **Definition**
    Resource ID, which is the same as the firewall instance ID **fw_instance_id**.
    **Constraints**
    N/A
  data.records.[N].name
    string    **Definition**
    Firewall creation timestamp.
    **Constraints**
    N/A
  data.records.[N].fw_instance_name
    string    **Definition**
    Firewall name.
    **Constraints**
    N/A
  data.records.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID, which is generated after the enterprise project is supported for a user.
    **Constraints**
    N/A
  data.records.[N].ha_type
    integer    **Definition**
    Cluster type.
    **Constraints**
    N/A
    **Range**
    - **0**: Active/standby mode, which involves four nodes. Two active nodes form a cluster, and the other two nodes are the standby nodes of the active nodes.
    - **1**: Cluster mode, which involves only two nodes.
  data.records.[N].charge_mode
    integer    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **0**: yearly/monthly
    - **1**: pay-per-use
    **Default Value**
    N/A
  data.records.[N].service_type
    integer    **Definition**
    Firewall protection type.
    **Constraints**
    N/A
    **Range**
    Currently, only **0** (Internet protection) is supported.
  data.records.[N].engine_type
    integer    **Definition**
    Engine type.
    **Constraints**
    N/A
    **Range**
    - **0**: self-developed engine
    - **1**: Hillstone engine
    - **3**: Topsec engine
  data.records.[N].flavor.version
    integer    **Definition**
    Firewall edition.
    **Range**
    - **0**: standard edition
    - **1**: professional edition
    - **3**: basic edition
  data.records.[N].flavor.eip_count
    integer    **Definition**
    Number of EIPs.
    **Range**
    N/A
  data.records.[N].flavor.vpc_count
    integer    **Definition**
    Number of VPCs.
    **Range**
    N/A
  data.records.[N].flavor.bandwidth
    integer    **Definition**
    Bandwidth, in Mbit/s.
    **Range**
    N/A
  data.records.[N].flavor.log_storage
    integer    **Definition**
    Log storage, in bytes.
    **Range**
    N/A
  data.records.[N].flavor.default_bandwidth
    integer    **Definition**
    Default firewall bandwidth, in Mbit/s.
    **Range**
    The value is 10 for the yearly/monthly standard edition, 50 for the yearly/monthly professional edition, and 200 for the pay-per-use professional edition.
  data.records.[N].flavor.default_eip_count
    integer    **Definition**
    Default number of EIPs.
    **Range**
    The value is 20 for the yearly/monthly standard edition, 50 for the yearly/monthly professional edition, and 1000 for the pay-per-use professional edition.
  data.records.[N].flavor.default_log_storage
    integer    **Definition**
    Default log storage, in bytes.
    **Range**
    N/A
  data.records.[N].flavor.default_vpc_count
    integer    **Definition**
    Default number of VPCs.
    **Constraints**
    The value is 0 for the yearly/monthly standard edition, 2 for the yearly/monthly professional edition, and 5 for the pay-per-use professional edition.
  data.records.[N].status
    integer    **Definition**
    Firewall status list.
    **Constraints**
    N/A
    **Range**
    - **1**: waiting for payment
    - **0**: creating
    - **1**: deleting
    - **2**: running
    - **3**: upgrading
    - **4**: deleted
    - **5**: frozen
    - **6**: creation failed
    - **7**: deletion failed
    - **8**: freezing failed
    - **9**: storing
    - **10**: storage failed
    - **11**: upgrade failed
  data.records.[N].tags
    string    **Definition**
    Tag list, which is a JSON string converted from the tag key value map, for example, "{\"key\":\"value\"}".
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 1,
    "offset": 0,
    "project_id": "14181c1245cf4fd786824efe1e2b9388",
    "records": [
      {
        "charge_mode": 0,
        "engine_type": 1,
        "enterprise_project_id": "default",
        "flavor": {
          "bandwidth": 50,
          "default_bandwidth": 50,
          "default_eip_count": 50,
          "default_log_storage": 0,
          "default_vpc_count": 2,
          "eip_count": 50,
          "log_storage": 0,
          "version": 1,
          "vpc_count": 6
        },
        "fw_instance_id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
        "fw_instance_name": "test",
        "ha_type": 0,
        "name": "1709176078374",
        "resource_id": "ebf891cd-2163-48a0-9963-6309f99dd3c4",
        "service_type": 0,
        "status": 2,
        "tags": "{\"key_test3\":\"value_test3\"}"
      }
    ],
    "total": 18
  },
  "has_ndr": false,
  "is_support_basic_version": true,
  "is_support_buy_professional": false,
  "is_support_postpaid": true,
  "user_support_eps": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

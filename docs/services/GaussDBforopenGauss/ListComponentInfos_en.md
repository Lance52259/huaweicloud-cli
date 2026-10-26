# ListComponentInfos

This API is used to query components of an Instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/components`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --availability_zone_id
    optional    string    query    ID of the AZ where the primary component is located. The default value is **ALL**, indicating that component information of nodes in all AZs of the instance is queried
    When you query the AZ where a primary DN is located, the information of all DNs in the same shard as the primary DN is displayed.
    When you query the AZ where a CN is located, only the CN information in the AZ is displayed.
    When you query the AZ where a component (except CNs or DNs) is located, information about all components of the same type is returned. If there is no such a component, no information is returned.
  --component_type
    optional    string    query    Component type. The default value is **ALL**.
    Value:
      **ALL**: All component types are queried.
      **CN**: CN component type is queried.
      **DN**: DN component type is queried.
      **CM**: CMS component type is queried.
      **GTM**: GTM component type is queried.
      **ETCD**: ETCD component type is queried.
  --limit
    optional    integer    query    Number of records to be queried. The default value is **100**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    integer    query    Index offset. If **offset** is set to N, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListComponentInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListComponentInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_id": "value",
    "component_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListComponentInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].id
    string    Node ID.
  nodes.[N].components.[N].id
    string    Component ID. If the component type is DN and the component ID is 6001, the parameter value is **dn_6001**.
  nodes.[N].components.[N].role
    string    Node type. The value can be **master** or **slave**, indicating the primary node and standby node respectively.
  nodes.[N].components.[N].status
    string    Component status.
    **Primary**: The component is primary.
    **Normal**: The component is normal.
    **Down**: The component is down.
    **Standby**: The component is standby.
    **StateFollower**: The ETCD is standby.
    **StateLeader**: The ETCD is primary.
    **StateCandidate**: The ETCD is in arbitration.
  nodes.[N].components.[N].distributed_id
    string    Group ID, which is used to identify whether DNs are in the same shard. This parameter is suitable only for DNs. For other components, the value is an empty string.
  nodes.[N].components.[N].type
    string    Node type.The value can be **DN**, **CN**, **GTM**, **CM**, **ETCD**.
  nodes.[N].components.[N].detail
    string    Details.
  nodes.[N].name
    string    Node name.
  nodes.[N].availability_zone_id
    string    Code of the AZ where the node is.
  nodes.[N].description
    string    AZ information.
  nodes.[N].status
    string    Node status.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "nodes": [
    {
      "components": [
        {
          "id": "dn_6002",
          "role": "slave",
          "status": "Standby"
        }
      ],
      "id": "08a5547794bb45799b278f1f749810b5no14"
    },
    {
      "components": [
        {
          "id": "gtm_1001",
          "role": "master",
          "status": "Primary"
        }
      ],
      "id": "72f16cfd29114cc3952986f4f7f6949cno14"
    },
    {
      "components": [
        {
          "id": "cn_5001",
          "role": "master",
          "status": "Normal"
        }
      ],
      "id": "e034dc409e954d3c969067a5f4d08a04no14"
    },
    {
      "components": [
        {
          "id": "cm_2",
          "role": "slave",
          "status": "Standby"
        },
        {
          "id": "etcd_7002",
          "role": "Slave",
          "status": "StateFollower"
        }
      ],
      "id": "4e7ac456d0ea40378540e1bdc31b002eno14"
    },
    {
      "components": [
        {
          "id": "gtm_1003",
          "role": "slave",
          "status": "Standby"
        }
      ],
      "id": "cf6aa451264540659da78c703c9d2f01no14"
    },
    {
      "components": [
        {
          "id": "dn_6001",
          "role": "master",
          "status": "Primary"
        }
      ],
      "id": "0432859829c1440591b4a2341ee3319cno14"
    },
    {
      "components": [
        {
          "id": "dn_6002",
          "role": "slave",
          "status": "Standby"
        },
        {
          "id": "etcd_7003",
          "role": "slave,",
          "status": "StateLeader"
        }
      ],
      "id": "d51838ca62a4439a89057a65c58aa29fno14"
    },
    {
      "components": [
        {
          "id": "gtm_1002",
          "role": "slave",
          "status": "Standby"
        }
      ],
      "id": "8b3a1baa1a5b40738710f3c711463bbdno14"
    },
    {
      "components": [
        {
          "id": "cm_1",
          "role": "master",
          "status": "Primary"
        },
        {
          "id": "etcd_7001",
          "role": "master,",
          "status": "StateFollower"
        }
      ],
      "id": "0ac079fd8b47421c86eac277b4f295c2no14"
    },
    {
      "components": [
        {
          "id": "dn_6003",
          "role": "slave",
          "status": "Standby"
        }
      ],
      "id": "fc7ebed1eccd4221b4456a2f819ae572no14"
    }
  ],
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

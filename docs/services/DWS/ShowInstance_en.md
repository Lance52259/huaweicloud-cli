# ShowInstance

This API is used to query an instance.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Cluster ID.
```

## Examples

```bash
hcloud DWS ShowInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  configuration_status
    string    Configuration status
  params_group_id
    string    Parameter group ID
  type
    string    Type
  subnet_id
    string    Subnet ID
  role
    string    Role
  internal_subnet_id
    string    Specifies the internal subnet ID
  group
    string    Group
  secure_group
    string    Security group
  vpc
    string    VPC
  azcode
    string    Code
  region
    string    Region
  cluster_id
    string    Cluster ID
  created
    string    Time when the instance is created
  updated
    string    Time when the instance is updated
  status
    string    Running status
  name
    string    Name
  links.[N].rel
    string    Association
  links.[N].href
    string    Connections
  id
    string    ID
  flavor.id
    string    ID
  flavor.links.[N].rel
    string    Association
  flavor.links.[N].href
    string    Connections
  volume.type
    string    Type
  volume.used
    number    Connections
  volume.size
    integer    Size
  datastore.type
    string    Type
  datastore.version
    string    Version
  fault.message
    string    Information
  fault.created
    string    Creator
  fault.details
    string    Details
  configuration.id
    string    ID
  configuration.name
    string    Name
  configuration.links.[N].rel
    string    Association
  configuration.links.[N].href
    string    Connections
  locality
    string    Location
  replicas.[N].id
    string    ID
  replicas.[N].name
    string    Name
  replicas.[N].links.[N].rel
    string    Association
  replicas.[N].links.[N].href
    string    Connections
  db_user
    string    Database user
  storage_engine
    string    Storage engine
  pay_model
    integer    Payment method
  public_ip
    string    Public IP address
  traffic_ip
    string    Traffic IP address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "azcode": "cn-north-7c",
  "cluster_id": "bcdfb00c-a5e3-4896-83c7-3c397ed99f28",
  "configuration": {
    "id": "1fd0a140-c487-4b95-bf9a-243fe3d7468a",
    "links": [
      {
        "href": "",
        "rel": "self"
      },
      {
        "href": "",
        "rel": "bookmark"
      }
    ],
    "name": null
  },
  "configuration_status": "In-Sync",
  "created": "2025-05-11T10:07:06",
  "datastore": {
    "type": "dws",
    "version": "9.1.0.215"
  },
  "db_user": "dbadmin",
  "fault": null,
  "flavor": {
    "id": "3228254e-81c6-4975-bb45-5d8365ab5f25",
    "links": [
      {
        "href": "",
        "rel": "self"
      },
      {
        "href": "",
        "rel": "bookmark"
      }
    ]
  },
  "group": "cn-1",
  "id": "a83ed6f4-8062-427f-81bc-1dd0546acb43",
  "internal_subnet_id": "b37dceca-dec6-4128-8d57-abd0b6ce0cbe",
  "links": [
    {
      "href": "",
      "rel": "self"
    },
    {
      "href": "",
      "rel": "bookmark"
    }
  ],
  "locality": null,
  "name": "dws-apie-dws-cn-cn-1-1",
  "params_group_id": "1fd0a140-c487-4b95-bf9a-243fe3d7468a",
  "pay_model": 0,
  "public_ip": null,
  "region": "cn-north-7",
  "replicas": null,
  "role": "Standalone",
  "secure_group": "cd15fdcd-c7d5-4660-bb78-30e701e80775",
  "status": "ACTIVE",
  "storage_engine": null,
  "subnet_id": "b530bb2b-724b-477e-bd55-b4428ae91fdf",
  "traffic_ip": "192.200.132.176",
  "type": "dws-cn",
  "updated": "2025-05-11T10:07:06",
  "volume": null,
  "vpc": "28e65e71-0b08-4f04-a05f-1603f869cd1f"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

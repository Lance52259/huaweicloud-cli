# ShowEngine

This API is used to query details about an microservice engine.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v2/{{project_id}}/enginemgr/engines/{{engine_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID. Default enterprise project: default. Default ID: 0.
  --engine_id
    required    string    path    ID of an microservice engine.
```

## Examples

```bash
hcloud CSE ShowEngine --cli-profile=profileName --project_id=value --engine_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of a microservice engine.
  name
    string    Name of a microservice engine.
  description
    string    Description of a microservice engine.
  authType
    string    Authentication type of a microservice engine.
  flavor
    string    Flavor of a microservice engine.
  payment
    string    Billing mode of a microservice engine.
  version
    string    Current version of a microservice engine.
  latestVersion
    string    Latest version of a microservice engine.
  status
    string    Status of a microservice engine.
  beDefault
    boolean    Whether a default engine is used.
  createUser
    string    Creator of a microservice engine.
  createTime
    integer    Creation time of a microservice engine.
  cceSpec.id
    integer    CCE specification ID of a microservice engine.
  cceSpec.engineId
    string    ID of a microservice engine.
  cceSpec.specType
    string    CCE cluster deployment type of a microservice engine.
  cceSpec.cluster
    string    CCE cluster information about a microservice engine. Currently, the value is null.
  cceSpec.clusterId
    string    CCE cluster ID of a microservice engine.
  cceSpec.clusterNodes.clusterNodes.[N].id
    string    CCE node ID of a microservice engine.
  cceSpec.clusterNodes.clusterNodes.[N].az
    string    AZ to which the CCE cluster of a microservice engine belongs.
  cceSpec.clusterNodes.clusterNodes.[N].ip
    string    CCE node IP address of a microservice engine.
  cceSpec.clusterNodes.clusterNodes.[N].label
    string    CCE node label of a microservice engine.
  cceSpec.clusterNodes.clusterNodes.[N].status
    string    CCE node status of a microservice engine.
  cceSpec.flavor
    string    CCE cluster flavor of a microservice engine.
  cceSpec.region
    string    Region where the CCE cluster of a microservice engine is located.
  cceSpec.version
    string    CCE cluster version of a microservice engine.
  cceSpec.extendParam
    string    Additional parameter of the CCE cluster of a  microservice engine.
  externalEntrypoint.externalAddress
    string    External IP address of a microservice engine.
  externalEntrypoint.publicAddress
    string    Public network address of a microservice engine.
  externalEntrypoint.serviceEndpoint.{*}.masterEntrypoint
    string    Primary IPv4 address for accessing a microservice engine component.
  externalEntrypoint.serviceEndpoint.{*}.masterEntrypointIpv6
    string    Primary IPv6 address for accessing a microservice engine component.
  externalEntrypoint.serviceEndpoint.{*}.slaveEntrypoint
    string    Secondary IPv4 address for accessing a microservice engine component.
  externalEntrypoint.serviceEndpoint.{*}.slaveEntrypointIpv6
    string    Secondary IPv6 address for accessing a microservice engine component.
  externalEntrypoint.serviceEndpoint.{*}.type
    string    Type of a microservice engine component.
  externalEntrypoint.publicServiceEndpoint.{*}.masterEntrypoint
    string    Primary IPv4 address for accessing a microservice engine component.
  externalEntrypoint.publicServiceEndpoint.{*}.masterEntrypointIpv6
    string    Primary IPv6 address for accessing a microservice engine component.
  externalEntrypoint.publicServiceEndpoint.{*}.slaveEntrypoint
    string    Secondary IPv4 address for accessing a microservice engine component.
  externalEntrypoint.publicServiceEndpoint.{*}.slaveEntrypointIpv6
    string    Secondary IPv6 address for accessing a microservice engine component.
  externalEntrypoint.publicServiceEndpoint.{*}.type
    string    Type of a microservice engine component.
  reference.vpc
    string    VPC name.
  reference.azList.[N]
    array<string>    List of AZs for microservice engine deployment.
  reference.networkId
    string    Subnet network ID of a microservice engine.
  reference.subnetCidr
    string    IPv4 subnet division of a microservice engine.
  reference.subnetCidrV6
    string    IPv6 subnet division of a microservice engine.
  reference.subnetGateway
    string    Subnet gateway of a microservice engine.
  reference.publicIpId
    string    Public network address ID of a microservice engine.
  reference.serviceLimit
    string    Total number of microservices supported by a microservice engine.
  reference.instanceLimit
    string    Total number of instances supported by a microservice engine.
  reference.inputs.{*}
    string    Additional parameter of a microservice engine.
  latestJobId
    integer    ID of the latest job of a microservice engine.
  enterpriseProjectId
    string    ID of the enterprise project to which a microservice engine belongs.
  enterpriseProjectName
    string    Name of the enterprise project to which a microservice engine belongs.
  engineAdditionalActions.[N]
    array<string>    Additional operations allowed by a microservice engine.
  specType
    string    Deployment type of a microservice engine.
  type
    string    Microservice engine type. CSE indicates an Exclusive ServiceComb engine, and CSE_Share indicates a professional one.
  projectId
    string    ID of the project to which a microservice engine belongs.
  vmIds.[N]
    array<string>    ID list of VMs used by the current engine on the resource tenant side
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authType": "NONE",
  "beDefault": true,
  "cceSpec": {
    "cluster": "",
    "clusterId": "41115a6f-912f-11eb-9af9-0255ac100188",
    "clusterNodes": {
      "clusterNodes": [
        {
          "az": "test",
          "id": "c13aaf5c-2192-421c-8e03-522e2b9a06b5",
          "ip": "172.31.25.277",
          "label": "test",
          "status": "Active"
        }
      ]
    },
    "engineId": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
    "extendParam": "",
    "flavor": "string",
    "id": 7465,
    "region": "test",
    "specType": "CCE",
    "version": ""
  },
  "createTime": 1635576800332,
  "createUser": "string",
  "description": "string",
  "engineAdditionalActions": [
    "Noting"
  ],
  "enterpriseProjectId": "0",
  "enterpriseProjectName": "default",
  "externalEntrypoint": {
    "externalAddress": "192.168.0.169",
    "publicAddress": "",
    "publicServiceEndpoint": {
      "serviceCenter": {
        "masterEntrypoint": "",
        "masterEntrypointIpv6": "",
        "slaveEntrypoint": "",
        "slaveEntrypointIpv6": "",
        "type": "REGISTRY"
      }
    },
    "serviceEndpoint": {
      "serviceCenter": {
        "masterEntrypoint": "https://192.168.0.169:30110",
        "masterEntrypointIpv6": "https://[2407:c080:11f0:11:b11d:675c:97ab:65f6]:30110",
        "slaveEntrypoint": "",
        "slaveEntrypointIpv6": "",
        "type": "REGISTRY"
      }
    }
  },
  "flavor": "cse.s1.medium2",
  "id": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
  "latestJobId": 12339,
  "latestVersion": "2.3.4",
  "name": "test",
  "payment": "0",
  "projectId": "string",
  "reference": {
    "azList": [
      "string"
    ],
    "inputs": {
      "is_arm_cluster": "false",
      "nodeFlavor": "s6.large.2"
    },
    "instanceLimit": "200",
    "networkId": "88550801-e892-4f8e-b21b-f7147f604f69",
    "publicIpId": "",
    "serviceLimit": "200",
    "subnetCidr": "192.168.0.0/24",
    "subnetCidrV6": "2407:c080:11f0:11::/64",
    "subnetGateway": "192.168.0.2",
    "vpc": "vpc-test"
  },
  "specType": "CSE2",
  "status": "Creating",
  "type": "CSE",
  "version": "2.3.1",
  "vmIds": []
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# CreateEngine

This API is used to create a microservice engine, including Exclusive ServiceComb/Configuration Center/Application Gateway

- Service: CSE (CSE)
- API Version: v1
- Request: `POST /v2/{{project_id}}/enginemgr/engines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID. Default enterprise project: default. Default ID: 0.
  --authType
    required    string    body    Authentication mode of a microservice engine. RBAC indicates security authentication, and NONE indicates no authentication.
  --flavor
    required    string    body    Flavor of a microservice engine.
  --name
    required    string    body    Name of a microservice engine. The value contains 3 to 24 characters, including letters, digits, and hyphens (-), and starts with a letter but cannot end with a hyphen (-).
  --networkId
    required    string    body    Subnet ID of a microservice engine.
  --payment
    required    string    body    Billing mode of a microservice engine. 1 indicates pay-per-use.
  --specType
    required    string    body    Deployment type of a microservice engine.
  --subnetCidr
    required    string    body    Subnet division of a microservice engine.
  --vpc
    required    string    body    VPC name.
  --auth_cred.pwd
    optional    string    body    Password of the default user root of a microservice engine with security authentication enabled.
  --azList.[N]
    optional    array<string>    body    List of AZs at the current region.
  --capacityProductId
    optional    string    body    The ID of capacity product
  --description
    optional    string    body    Description of a microservice engine. The value contains 0 to 255 characters.
  --elbid
    optional    string    body    The ID of ELB which is applied by gateway
  --enginestateInfo.cluster
    optional    boolean    body    Whether it is at the cluster level
  --enginestateInfo.singleEngine
    optional    boolean    body    Whether it is a single engine or not
  --enginestateInfo.twinClusters
    optional    boolean    body    Whether it is at the twin cluster level
  --enterpriseProject.created_at
    optional    string    body    The creation time of enterprise project
  --enterpriseProject.description
    optional    string    body    The description of enterprise project
  --enterpriseProject.id
    optional    string    body    The id of enterprise project
  --enterpriseProject.label
    optional    string    body    The label of enterprise project
  --enterpriseProject.name
    optional    string    body    The name of enterprise project
  --enterpriseProject.status
    optional    integer    body    The status of enterprise project
  --enterpriseProject.updated_at
    optional    string    body    The update time of enterprise project
  --flavorType.availableCpuMemory
    optional    string    body    The Cpu memory of available zone
  --flavorType.availablePrefix
    optional    string    body    The prefix of available zone
  --flavorType.cloudServiceType
    optional    string    body    The type of cloud service
  --flavorType.currentflavor
    optional    string    body    The current flavor of gateway
  --flavorType.disable
    optional    boolean    body    Whether the gateway is disable
  --flavorType.flavor
    optional    string    body    The flavor of gateway
  --flavorType.id
    optional    string    body    The id of flavor of gateway
  --flavorType.licenseAmount
    optional    integer    body    The amount of license of gateway
  --flavorType.linear
    optional    boolean    body    Whether is is linear
  --flavorType.microGatewayFlavor
    optional    string    body    The flavor of gateway
  --flavorType.nodeFlavor.[N]
    optional    array<string>    body    The flavor of node of gateway
  --flavorType.nodeLimit
    optional    string    body    The limit of nodes of gateway
  --flavorType.spec
    optional    string    body    The type of node of gateway
  --flavorType.specType
    optional    string    body    The type of engine
  --inputs.{*}
    optional    string    body    Additional parameter of a microservice engine.
  --isFree
    optional    boolean    body    Whether it is free
  --maintenanceConfig.time
    optional    string    body    The time of maintenance
  --maintenanceConfig.zone
    optional    string    body    The zone of the time of maintenance
  --periodType
    optional    integer    body    The stage of creation
  --productId
    optional    string    body    The ID of product
  --publicIpId
    optional    string    body    Public network address ID of a microservice engine. Currently, the value is null.
  --resourceParams.isAutoRenew
    optional    integer    body    Whether it is auto renew
  --subnetName
    optional    string    body    The name of subnet
  --tags.[N]
    optional    array<string>    body    The tags of gateway
  --vpcCidr
    optional    string    body    VPC partitioning of gateways
  --vpcId
    optional    string    body    VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSE CreateEngine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSE CreateEngine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authType": "value",
    "auth_cred": {
      "pwd": "value"
    },
    "azList": [
      {}
    ],
    "capacityProductId": "value",
    "description": "value",
    "elbid": "value",
    "enginestateInfo": {
      "cluster": true,
      "singleEngine": true,
      "twinClusters": true
    },
    "enterpriseProject": {
      "created_at": "value",
      "description": "value",
      "id": "value",
      "label": "value",
      "name": "value",
      "status": 1,
      "updated_at": "value"
    },
    "flavor": "value",
    "flavorType": {
      "availableCpuMemory": "value",
      "availablePrefix": "value",
      "cloudServiceType": "value",
      "currentflavor": "value",
      "disable": true,
      "flavor": "value",
      "id": "value",
      "licenseAmount": 1,
      "linear": true,
      "microGatewayFlavor": "value",
      "nodeFlavor": [
        {}
      ],
      "nodeLimit": "value",
      "spec": "value",
      "specType": "value"
    },
    "inputs": {
      "{*}": "value"
    },
    "isFree": true,
    "maintenanceConfig": {
      "time": "value",
      "zone": "value"
    },
    "name": "value",
    "networkId": "value",
    "payment": "value",
    "periodType": 1,
    "productId": "value",
    "publicIpId": "value",
    "resourceParams": {
      "isAutoRenew": 1
    },
    "specType": "value",
    "subnetCidr": "value",
    "subnetName": "value",
    "tags": [
      {}
    ],
    "vpc": "value",
    "vpcCidr": "value",
    "vpcId": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSE CreateEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the microservice engine to be created.
  name
    string    Name of the microservice engine to be created.
  jobId
    integer    ID of a microservice engine job.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "891bf21a-4024-4f47-b38c-bd259ca8f10a",
  "jobId": 17655,
  "name": "test"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

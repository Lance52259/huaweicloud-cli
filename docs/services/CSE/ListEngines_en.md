# ListEngines

This API is used to query the microservice engine list.

- Service: CSE (CSE)
- API Version: v1
- Request: `GET /v2/{{project_id}}/enginemgr/engines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    string    query    Number of items displayed on each page.
  --offset
    optional    integer    query    Offset.
  --type
    optional    string    query    set ALL/CSE/Nacos/MicroGateway to get engine list.
```

## Examples

```bash
hcloud CSE ListEngines --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of exclusive microservice engines that meet the search criteria
  data.[N].id
    string    ID of a microservice engine.
  data.[N].name
    string    Name of a microservice engine.
  data.[N].enterpriseProjectId
    string    ID of the enterprise project to which a microservice engine belongs.
  data.[N].enterpriseProjectName
    string    Name of the enterprise project to which a microservice engine belongs.
  data.[N].type
    string    Microservice engine type. CSE indicates an Exclusive ServiceComb, and CSE_Share indicates a professional ServiceComb.
  data.[N].description
    string    Description of an microservice engine.
  data.[N].flavor
    string    Flavor of an microservice engine.
  data.[N].payment
    string    Billing mode of a microservice engine. 0 indicates yearly/monthly, 1 indicates pay-per-use, and 2 indicates free of charge.
  data.[N].authType
    string    Authentication  mode of an Exclusive ServiceComb engine or Configuration Center engine. Value: RBAC or NONE.
  data.[N].status
    string    Current status of a microservice engine.
  data.[N].externalAddress
    string    External IP address of a microservice engine.
  data.[N].serviceEndpoint.{*}.masterEntrypoint
    string    Primary IPv4 address for accessing a microservice engine component.
  data.[N].serviceEndpoint.{*}.masterEntrypointIpv6
    string    Primary IPv6 address for accessing a microservice engine component.
  data.[N].serviceEndpoint.{*}.slaveEntrypoint
    string    Secondary IPv4 address for accessing a microservice engine component.
  data.[N].serviceEndpoint.{*}.slaveEntrypointIpv6
    string    Secondary IPv6 address for accessing a microservice engine component.
  data.[N].serviceEndpoint.{*}.type
    string    Type of a microservice engine component.
  data.[N].publicAddress
    string    Public IP address of a microservice engine.
  data.[N].publicServiceEndpoint.{*}.masterEntrypoint
    string    Primary IPv4 address for accessing a microservice engine component.
  data.[N].publicServiceEndpoint.{*}.masterEntrypointIpv6
    string    Primary IPv6 address for accessing a microservice engine component.
  data.[N].publicServiceEndpoint.{*}.slaveEntrypoint
    string    Secondary IPv4 address for accessing a microservice engine component.
  data.[N].publicServiceEndpoint.{*}.slaveEntrypointIpv6
    string    Secondary IPv6 address for accessing a microservice engine component.
  data.[N].publicServiceEndpoint.{*}.type
    string    Type of a microservice engine component.
  data.[N].totalInstance
    integer    Total number of instances supported by a microservice engine.
  data.[N].usedInstance
    integer    Total number of used instances.
  data.[N].availableInstance
    integer    Total number of available instances.
  data.[N].version
    string    Current version of a microservice engine.
  data.[N].latestVersion
    string    Latest version of a microservice engine.
  data.[N].createTime
    integer    Creation time of a microservice engine.
  data.[N].dueTo
    integer    Expiration time of a microservice engine.
  data.[N].latestJobId
    integer    ID of the latest job of a microservice engine.
  data.[N].engineAdditionalActions.[N]
    array<string>    Additional operations allowed by a microservice engine.
  data.[N].specType
    string    Deployment type of a microservice engine.
  data.[N].reference.vpc
    string    VPC name.
  data.[N].reference.azList.[N]
    array<string>    List of AZs for microservice engine deployment.
  data.[N].reference.networkId
    string    Subnet network ID of a microservice engine.
  data.[N].reference.subnetCidr
    string    IPv4 subnet division of a microservice engine.
  data.[N].reference.subnetCidrV6
    string    IPv6 subnet division of a microservice engine.
  data.[N].reference.subnetGateway
    string    Subnet gateway of a microservice engine.
  data.[N].reference.publicIpId
    string    Public network address ID of a microservice engine.
  data.[N].reference.serviceLimit
    string    Total number of microservices supported by a microservice engine.
  data.[N].reference.instanceLimit
    string    Total number of instances supported by a microservice engine.
  data.[N].reference.inputs.{*}
    string    Additional parameter of a microservice engine.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "authType": "RBAC",
      "availableInstance": 0,
      "createTime": 0,
      "description": "string",
      "dueTo": 0,
      "engineAdditionalActions": [
        "Noting"
      ],
      "enterpriseProjectId": "string",
      "enterpriseProjectName": "string",
      "externalAddress": "string",
      "flavor": "cse.s1.small2",
      "id": "string",
      "latestJobId": 0,
      "latestVersion": "string",
      "name": "string",
      "payment": "string",
      "publicAddress": "string",
      "publicServiceEndpoint": {
        "{*}": {
          "masterEntrypoint": "string",
          "masterEntrypointIpv6": "string",
          "slaveEntrypoint": "string",
          "slaveEntrypointIpv6": "string",
          "type": "REGISTRY"
        }
      },
      "reference": {
        "azList": [
          "string"
        ],
        "inputs": {
          "{*}": "string"
        },
        "instanceLimit": "string",
        "networkId": "string",
        "publicIpId": "string",
        "serviceLimit": "string",
        "subnetCidr": "string",
        "subnetCidrV6": "string",
        "subnetGateway": "string",
        "vpc": "string"
      },
      "serviceEndpoint": {
        "{*}": {
          "masterEntrypoint": "string",
          "masterEntrypointIpv6": "string",
          "slaveEntrypoint": "string",
          "slaveEntrypointIpv6": "string",
          "type": "REGISTRY"
        }
      },
      "specType": "CCE",
      "status": "Creating",
      "totalInstance": 0,
      "type": "CSE",
      "usedInstance": 0,
      "version": "string"
    }
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

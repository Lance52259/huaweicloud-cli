# ListFlavors

This API is used to query DDM node classes available in an AZ.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v2/{{project_id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine_id
    required    string    query    Engine ID, which can be obtained by calling the API for querying DDM engine information
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 128. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListFlavors --cli-profile=profileName --project_id=value --engine_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  computeFlavorGroups.[N].computeFlavors.[N].architecture
    string    Compute resource architecture type. There are two architecture types: x86 and Arm.
  computeFlavorGroups.[N].computeFlavors.[N].azStatus
    object    AZ status.
  computeFlavorGroups.[N].computeFlavors.[N].code
    string    VM flavor types recorded in DDM.
  computeFlavorGroups.[N].computeFlavors.[N].cpu
    string    Number of vCPUs.
  computeFlavorGroups.[N].computeFlavors.[N].dbType
    string    Engine type.
  computeFlavorGroups.[N].computeFlavors.[N].extendFields
    object    Extension field for storing AZ information.
  computeFlavorGroups.[N].computeFlavors.[N].groupType
    string    Compute resource architecture type. There are two architecture types: x86 and Arm.
  computeFlavorGroups.[N].computeFlavors.[N].iaasCode
    string    VM flavor type recorded by the IaaS layer.
  computeFlavorGroups.[N].computeFlavors.[N].id
    string    Flavor ID.
  computeFlavorGroups.[N].computeFlavors.[N].maxConnections
    string    Maximum number of connections.
  computeFlavorGroups.[N].computeFlavors.[N].mem
    string    Memory size in GB.
  computeFlavorGroups.[N].computeFlavors.[N].regionStatus
    string    Region status.
  computeFlavorGroups.[N].computeFlavors.[N].serverType
    string    Compute resource type.
  computeFlavorGroups.[N].computeFlavors.[N].typeCode
    string    Resource type code.
  computeFlavorGroups.[N].groupType
    string    Compute resource architecture type. There are two architecture types: x86 and Arm.
  computeFlavorGroups.[N].limit
    integer    Number of records displayed on each page.
  computeFlavorGroups.[N].offset
    integer    Which page the server starts returning items.
  computeFlavorGroups.[N].total
    integer    Total number of compute flavors.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "computeFlavorGroups": [
    {
      "computeFlavors": [
        {
          "architecture": "X86",
          "azStatus": {
            "az1xahz": "normal",
            "az2.dc0": "unsupported",
            "az2xahz": "normal",
            "az3xahz": "normal"
          },
          "code": "ddm.c3.large.2",
          "cpu": "2",
          "dbType": "DDM",
          "extendFields": {
            "azCode": "az2.dc0,az3xahz,az2xahz,az1xahz",
            "azDescription": "az2.dc0,az3xahz,az2xahz,az1xahz"
          },
          "iaasCode": "c3.large.2",
          "id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
          "maxConnections": "null",
          "mem": "4",
          "regionStatus": "normal",
          "serverType": "KVM",
          "typeCode": "hws.resource.type.ddm"
        }
      ],
      "groupType": "X86",
      "limit": 128,
      "offset": 0,
      "total": 6
    },
    {
      "computeFlavors": [
        {
          "architecture": "ARM",
          "azStatus": {
            "az1xahz": "normal",
            "az2.dc0": "unsupported",
            "az2xahz": "normal",
            "az3xahz": "normal"
          },
          "code": "ddm.rc6.large.2",
          "cpu": "4",
          "dbType": "DDM",
          "extendFields": {
            "azCode": "az2.dc0,az3xahz,az2xahz,az1xahz",
            "azDescription": "az2.dc0,az3xahz,az2xahz,az1xahz"
          },
          "groupType": "null",
          "iaasCode": "kc1.xlarge.2",
          "id": "87a6cb8b-0c56-3e16-a91d-9b680a1f8b7f",
          "maxConnections": "null",
          "mem": "8",
          "regionStatus": "normal",
          "serverType": "KVM",
          "typeCode": "hws.resource.type.ddm"
        }
      ],
      "groupType": "ARM",
      "limit": 128,
      "offset": 0,
      "total": 3
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ListFlavors

This API is used to query DDM node classes available in an AZ.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v2/{{project_id}}/flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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

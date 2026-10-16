# ExportInstanceInfos

This API is used to export the instance list.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --user_defined_columns.[N]
    required    array<string>    body    **Definition**:
    Fields to be exported.
    **Constraints**:
    N/A
    **Range**:
    name: instance name  id: instance ID  alias: instance description  editionMode: edition type  haModel: instance type  deployMode: deployment model  engine: DB engine version  hotfixVersions: upgraded hot patch versions  instanceStatus: instance status  payModel: billing mode  targetEngineVersion: target version  flavor: instance specifications  availableZones: AZs  privateIp: private IP address  dnsName: DNS  ipv6: IPv6 address  dbPort: database port  publicIp: EIP  createAt: creation time  volumeType: storage type  volumeSize: storage capacity  vpcName: VPC name  vpcId: VPC ID  securityGroupName: security group  enterpriseProjectName: enterprise project
    **Default Value**:
    N/A
  --instance_list.[N]
    optional    array<string>    body    **Definition**:
    Instance IDs. To obtain the value, see [Querying DB Instances](#EN-US_TOPIC_0000001977386834).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --language
    optional    string    body    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    zh-cn: Chinese  en-us: English
    **Default Value**:
    zh-cn
  --time_zone
    optional    string    body    **Definition**:
    Time zone.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_list": [
      {}
    ],
    "language": "value",
    "time_zone": "value",
    "user_defined_columns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    **Definition**:
    CSV format string.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Example"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ExportInstanceInfos

This API is used to export the instance list.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_list": [
      {}
    ],
    "language": "zh-cn",
    "time_zone": "+08:00",
    "user_defined_columns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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

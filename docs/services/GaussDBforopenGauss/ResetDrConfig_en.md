# ResetDrConfig

This API is used to reset DR configurations.
* DBS will be automatically authorized to access VPC resource information.
* DR-related configurations of the current instance will be reset.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3.5/{{project_id}}/instances/{{instance_id}}/reset-dr-config`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --opposite_data_cidr
    optional    string    body    **Definition**:
    Subnet CIDR blocks of the peer instance in the white. Use commas (,) to separate multiple CIDR blocks. To obtain the value, click the peer instance name on the Instances page to go to the Basic Information page, see the value of Subnet in the Network Information area. If this parameter is set to an empty string, the whitelist configurations are cleared.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss ResetDrConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

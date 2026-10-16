# ShowFlavorDetail

Query detailed information about a specification.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/flavors/{{flavor_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    required    string    path    Parameter Explanation:
    Specification ID.
    Constraints:
    Not involved.
    Value Range:
    ID returned by the instance specification list interface.
    Default Value:
    Not involved.
```

## Examples

```bash
hcloud CSS ShowFlavorDetail/v1 --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  str_id
    string    **Parameter Explanation**:
    Specification ID.
    **Value Range**:
    Not involved.
  name
    string    **Parameter Explanation**:
    Specification name.
    **Value Range**:
    Not involved.
  condOperationStatus
    string    **Parameter Explanation**:
    This parameter is a region-level configuration. If a specific AZ is not configured in the condOperationAz parameter, this parameter's value is used by default.
    **Value Range**:
    - normal: Commercially available.
    - sellout: Sold out.
  condOperationAz
    string    **Parameter Explanation**:
    This parameter is an AZ-level configuration. If a specific AZ is not configured in this parameter, the value of the condOperationAz parameter is used by default. The configuration format is "az(xx)". (xx) must contain the flavor status for the specific AZ; if left empty, it is an invalid configuration. The value range for the status is the same as for the condOperationStatus parameter.
    **Value Range**:
    Not involved.
  flavor_detail.[N].name
    string    **Parameter Explanation**:
    Attribute name.
    **Value Range**:
    - cpu: CPU attribute of the specification.
    - mem: Memory attribute of the specification.
    - diskrange: Disk capacity range attribute of the specification.
    - flavorTypeCn: Chinese specification category attribute.
    - flavorTypeEn: English specification category attribute.
  flavor_detail.[N].value
    string    **Parameter Explanation**:
    Attribute value.
    **Value Range**:
    Not involved.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "condOperationAz": "cn-north-7a(sellout),cn-north-7b(normal),cn-north-7c(normal)",
  "condOperationStatus": "normal",
  "flavor_detail": [
    {
      "name": "cpu",
      "value": "2"
    },
    {
      "name": "diskrange",
      "value": "40,800"
    },
    {
      "name": "flavorTypeCn",
      "value": "General Purpose Compute"
    },
    {
      "name": "flavorTypeEn",
      "value": "General computing"
    },
    {
      "name": "mem",
      "value": "8"
    }
  ],
  "name": "ess.spec-2u8g",
  "str_id": "b58dfcfb-5f73-4f05-8c06-5171b12fd618"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

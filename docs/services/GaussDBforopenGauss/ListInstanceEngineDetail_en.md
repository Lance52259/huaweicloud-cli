# ListInstanceEngineDetail

This API is used to query instances by engine version.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/datastore/instances`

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
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query. For example, if this parameter is set to 10, a maximum of 10 records can be displayed.
    **Constraints**:
    The value cannot be a negative number.
    **Range**:
    [1, 100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListInstanceEngineDetail --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  engine_instance_details.[N].engine_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].instance_name
    string    **Definition**:
    Instance name in the current region.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].status
    string    **Definition**:
    Instance status.  This parameter is returned only when pay-per-use instances are created.
    **Constraints**:
    N/A
    **Range**:
    BUILD: The instance is being created.
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].type
    string    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].solution
    string    **Definition**:
    Deployment model.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  engine_instance_details.[N].instances.[N].hotfix_versions
    string    **Definition**:
    Upgraded hot patch versions.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "engine_instance_details": [
    {
      "engine_version": 8.102
    },
    {
      "instances": [
        {
          "hotfix_versions": "8.102.0.1,8.102.0.2",
          "instance_id": "881208cd129e40e0ae587841e7c6ace1in14",
          "instance_name": "gauss-3c7d",
          "solution": "triset",
          "status": "nomal",
          "type": "centralization_standard"
        },
        {
          "hotfix_versions": "8.102.0.1,8.102.0.2",
          "instance_id": "20ba433bd7ee40da9cf35064f04f9e4cin14",
          "instance_name": "gauss-7875",
          "solution": "hcs2",
          "status": "normal",
          "type": "distributed"
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

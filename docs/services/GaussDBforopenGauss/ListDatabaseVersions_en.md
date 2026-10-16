# ListDatabaseVersions

This API is used to query DB engine versions supported by a DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.2/{{project_id}}/datastore/versions`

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
    N/A
    **Range**:
    [1,100]
    **Default Value**:
    100
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 2nd to 11th records are displayed.
    **Constraints**:
    N/A
    **Range**:
    [0,2^31-1]
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

```bash
hcloud GaussDBforopenGauss ListDatabaseVersions --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  database_versions.[N].software_version
    string    **Definition**：
    Three-digit DB engine version.
    **Range**：
    N/A
  database_versions.[N].hotfixes.[N].version
    string    **Definition**：
    Hot patch version.
    **Range**：
    N/A
  database_versions.[N].hotfixes.[N].create_time
    integer    **Definition**：
    Time when the hot patch was created. The value is a UNIX timestamp in milliseconds.
    **Range**：
    N/A
  database_versions.[N].hotfixes.[N].deploy_modes.[N].default_upgrade
    boolean    **Definition**：
    Default patch fix policy.
    **Range**：
    - true：You do not need to select the hot patch version to be installed. The current hot patch is installed by default.
    - false：You need to select the hot patch version to be installed.
  database_versions.[N].hotfixes.[N].deploy_modes.[N].update_time
    integer    **Definition**：
    Time when a hot patch installation policy was modified. The value is a UNIX timestamp in milliseconds.
    **Range**：
    N/A
  database_versions.[N].hotfixes.[N].deploy_modes.[N].mode
    string    **Definition**：
    Deployment model of the instance for which the patch can be installed.
    **Range**：
    - distributed：The deployment model can be either independent or combined (basic edition).
    - centralization_standard：The deployment model can be centralized.
  total
    integer    **Definition**：
    Total number of DB engine versions.
    **Range**：
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_versions": [
    {
      "hotfixes": [
        {
          "create_time": 1652084311000,
          "default_version": true,
          "deploy_modes": [
            {
              "default_upgrade": true,
              "update_time": 1652084311000
            }
          ],
          "version": "3.208.0.1"
        }
      ],
      "software_version": "3.208.0"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

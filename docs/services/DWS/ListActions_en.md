# ListActions

Query the tenant whitelist. Only the grayscale features supported by the current user are returned. Basic functions such as the cluster list are not controlled by the whitelist and are available to all users.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Parameter Description**:
    Number of records on each page.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default Value**:
    100
  --offset
    optional    integer    query    **Parameter Description**:
    Offset, which starts from 0 and equals the page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0
    **Default Value**:
    0
```

## Examples

```bash
hcloud DWS ListActions --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Parameter Description**:
    Total number.
    **Value Range**:
    Greater than 0.
  action_info.[N].action
    string    **Parameter Description**:
    Feature ID.
    **Value Range**:
    N/A.
  action_info.[N].description
    string    **Parameter Description**:
    Feature description. If the x-language request header is en-us, the description is in English. If it is zh-cn or is not passed, the description is in Chinese.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "action_info": [
    {
      "action": "TopologyFeature",
      "description": "Cluster topology."
    }
  ],
  "count": 31
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

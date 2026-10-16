# UpdateAgencyMapping

This API is used to update the mapping between a user or user group and an IAM agency.

- Service: MRS (MRS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/agency-mapping`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --agency_mappings.[N].agency
    required    string    body    Name of the IAM agency bound to the mapping.
  --agency_mappings.[N].agency_id
    required    string    body    Unique ID of the agency bound to the mapping.
  --agency_mappings.[N].identifier_type
    required    string    body    Agency type, which can be **User** or **Group**.
    - User: indicates that the mapping is for users. The username list is displayed in **identifiers**.
    - Group: indicates that the mapping is for user groups. The user group name list is displayed in **identifiers**.
  --agency_mappings.[N].identifiers.[N]
    required    array<string>    body    List of users or user groups mapped to the IAM agency.
```

## Examples

1. Run `hcloud MRS UpdateAgencyMapping/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateAgencyMapping/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_mappings": [
      {
        "agency": "value",
        "agency_id": "value",
        "identifier_type": "value",
        "identifiers": [
          {}
        ]
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateAgencyMapping/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

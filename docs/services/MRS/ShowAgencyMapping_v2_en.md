# ShowAgencyMapping

This API is used to obtain details about the mapping between a user or user group and an IAM agency.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/agency-mapping`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
```

## Examples

```bash
hcloud MRS ShowAgencyMapping/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agency_mappings.[N].agency
    string    Name of the IAM agency bound to the mapping.
  agency_mappings.[N].agency_id
    string    Unique ID of the agency bound to the mapping.
  agency_mappings.[N].identifier_type
    string    Agency type, which can be **User** or **Group**.
    - User: indicates that the mapping is for users. The username list is displayed in **identifiers**.
    - Group: indicates that the mapping is for user groups. The user group name list is displayed in **identifiers**.
  agency_mappings.[N].identifiers.[N]
    array<string>    List of users or user groups mapped to the IAM agency.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_mappings": [
    {
      "agency": "agency01",
      "agency_id": "092adc623c00d2ea4fdac01d4b637f0b",
      "identifier_type": "User",
      "identifiers": [
        "user01"
      ]
    },
    {
      "agency": "agency02",
      "agency_id": "065239307e00d3ae4f80c01d4bdafdfd",
      "identifier_type": "User",
      "identifiers": [
        "user02"
      ]
    },
    {
      "agency": "groupAgency",
      "agency_id": "08467a446200d5ac4ff9c01d56670c3b",
      "identifier_type": "Group",
      "identifiers": [
        "group01",
        "group02",
        "group03"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

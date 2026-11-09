# UpdateAgencyMapping

This API is used to update the mapping between a user or user group and an IAM agency.

- Service: MRS (MRS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/agency-mapping`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS UpdateAgencyMapping/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateAgencyMapping/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_mappings": [
      {
        "agency": "agency01",
        "agency_id": "092adc623c00d2ea4fdac01d4b637f0b",
        "identifier_type": "User",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS UpdateAgencyMapping/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result of the mapping update request. Value **succeeded** indicates that the operation is successful, and value **failed** indicates that the operation fails.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

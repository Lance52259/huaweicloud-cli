# ListVulnerabilities

This API is used to query the list of detected vulnerabilities.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/vulnerability/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --from_date
    optional    string    body    Search start time, for example, 2023-02-20T00:00:00.000Z.
  --limit
    optional    integer    body    Page size.
  --offset
    optional    integer    body    Offset.
  --order
    optional    string    body    Sorting order. Options: **DESC** and **ASC**.
  --sort_by
    optional    string    body    Sorting field: create_time | update_time
  --to_date
    optional    string    body    Search end time, for example, 2023-02-27T23:59:59.999Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListVulnerabilities/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListVulnerabilities/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListVulnerabilities/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  total
    integer    Total number of vulnerabilities.
  size
    integer    Page size.
  page
    integer    Offset.
  success
    boolean    Successful or not.
  data.[N].id
    string    Vulnerability ID.
  data.[N].format_version
    integer    Format version.
  data.[N].version
    integer    Version.
  data.[N].project_id
    string    ID of the current project.
  data.[N].workspace_id
    string    ID of the current workspace.
  data.[N].create_time
    string    Creation time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Timezone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone UTC+8 is used.
  data.[N].update_time
    string    Update time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Timezone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone UTC+8 is used.
  data.[N].dataclass_ref.id
    string    Unique identifier of a data class. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].dataclass_ref.name
    string    Data class name.
  data.[N].data_object.vul_name
    string    Vulnerability name.
  data.[N].data_object.first_observed_time
    string    First discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone UTC+8 is used.
  data.[N].data_object.batch_number
    string    Vulnerability batch number.
  data.[N].data_object.description
    string    Vulnerability description.
  data.[N].data_object.resource_num
    integer    Number of affected resources.
  data.[N].data_object.domain_id
    string    Tenant ID.
  data.[N].data_object.workspace_id
    string    Workspace ID.
  data.[N].data_object.remediation.recommendation
    string    Recommended rectification measures.
  data.[N].data_object.domain_name
    string    Tenant name.
  data.[N].data_object.update_time
    string    Update time.
  data.[N].data_object.is_deleted
    boolean    Whether to delete.
  data.[N].data_object.project_id
    string    Project ID.
  data.[N].data_object.extend_properties.operations.is_build_in
    string    Whether the attribute is built-in. **false**: The vulnerability is manually imported. **true**: The vulnerability is built-in.
  data.[N].data_object.region_name
    string    Region name.
  data.[N].data_object.id
    string    Vulnerability notice ID.
  data.[N].data_object.vulnerability_type.id
    string    Type ID.
  data.[N].data_object.vulnerability_type.category
    string    Vulnerability category.
  data.[N].data_object.vulnerability_type.category_en
    string    Vulnerability category in English.
  data.[N].data_object.vulnerability_type.category_zh
    string    Vulnerability category in Chinese.
  data.[N].data_object.vulnerability_type.vulnerability_type
    string    Vulnerability type.
  data.[N].data_object.vulnerability_type.vulnerability_type_en
    string    Vulnerability type in English.
  data.[N].data_object.vulnerability_type.vulnerability_type_zh
    string    Vulnerability type in Chinese.
  data.[N].data_object.create_time
    string    Creation time.
  data.[N].data_object.last_observed_time
    string    Last discovery time.
  data.[N].data_object.resource.id
    string    Resource ID.
  data.[N].data_object.resource.name
    string    Resource name.
  data.[N].data_object.resource.type
    string    Resource type.
  data.[N].data_object.resource.provider
    string    Provider.
  data.[N].data_object.resource.region_id
    string    Region ID.
  data.[N].data_object.resource.domain_id
    string    Tenant ID.
  data.[N].data_object.resource.project_id
    string    Project ID.
  data.[N].data_object.resource.ep_id
    string    Enterprise project ID.
  data.[N].data_object.resource.tags.{*}
    string    Resource tags.
  data.[N].data_object.count
    integer    Vulnerability count.
  data.[N].data_object.region_id
    string    Region ID.
  data.[N].data_object.vulnerability.id
    string    Vulnerability ID.
  data.[N].data_object.vulnerability.type
    integer    Vulnerability type ID.
  data.[N].data_object.vulnerability.url
    string    Vulnerability link.
  data.[N].data_object.vulnerability.status
    integer    Vulnerability status.
  data.[N].data_object.vulnerability.level
    string    Vulnerability severity.
  data.[N].data_object.vulnerability.reason
    string    Vulnerability cause.
  data.[N].data_object.vulnerability.solution
    string    Solution to fix the vulnerability.
  data.[N].data_object.vulnerability.repair_severity
    integer    Severity level.
  data.[N].data_object.vulnerability.related.[N]
    array<string>    Related vulnerabilities.
  data.[N].data_object.vulnerability.tags.[N]
    array<string>    Tag value.
  data.[N].data_object.dataclass_id
    string    Data classification ID.
  data.[N].data_object.version
    string    Vulnerability version.
  data.[N].data_object.data_source.domain_id
    string    Tenant ID.
  data.[N].data_object.data_source.project_id
    string    Project ID.
  data.[N].data_object.data_source.region_id
    string    Region ID.
  data.[N].data_object.data_source.company_name
    string    Company name.
  data.[N].data_object.data_source.source_type
    integer    Source type.
  data.[N].data_object.data_source.product_name
    string    Product name.
  data.[N].data_object.data_source.product_feature
    string    Product feature.
  data.[N].data_object.arrive_time
    string    Data arrival time.
  data.[N].data_object.environment.domain_id
    string    Tenant ID.
  data.[N].data_object.environment.domain_name
    string    Tenant name.
  data.[N].data_object.environment.project_id
    string    Project ID.
  data.[N].data_object.environment.region_id
    string    Region ID.
  data.[N].data_object.environment.region_name
    string    Region name.
  data.[N].data_object.environment.vendor_type
    string    Vendor type.
  data.[N].data_object.trigger_flag
    boolean    Whether to trigger the labeling.
  data.[N].data_object.handled
    integer    Handling status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2025-12-02T18:35:12.609Z+0800",
      "data_object": {
        "arrive_time": "2025-12-03T18:47:06.085Z+0800",
        "batch_number": "20251203",
        "count": 1,
        "create_time": "2025-12-02T18:35:12.609Z+0800",
        "data_source": {
          "company_name": "HHH",
          "domain_id": "ac74*****f4",
          "product_feature": "hvd",
          "product_name": "hss",
          "project_id": "1564*****a6",
          "region_id": "region_a",
          "source_type": 1
        },
        "dataclass_id": "ee44*****6a",
        "description": "vulnerability_a description",
        "domain_id": "ac74*****f4",
        "domain_name": "scc_*****09",
        "environment": {
          "domain_id": "ac74*****f4",
          "domain_name": "scc_*****09",
          "project_id": "1564*****a6",
          "region_id": "region_a",
          "region_name": "region_a",
          "vendor_type": "C"
        },
        "extend_properties": {
          "operations": {
            "is_build_in": "true"
          }
        },
        "first_observed_time": "2025-12-02T18:35:12.609Z+0800",
        "handled": 1,
        "id": "KB*****5",
        "is_deleted": false,
        "last_observed_time": "2025-12-03T18:47:10.068Z+0800",
        "project_id": "1564*****a6",
        "region_id": "region_a",
        "region_name": "region_a",
        "remediation": {
          "recommendation": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches."
        },
        "resource": {
          "domain_id": "ac74*****f4",
          "ep_id": "0",
          "id": "bf9d*****b6",
          "name": "hcss*****53",
          "project_id": "1564*****a6",
          "provider": "ecs",
          "region_id": "region_a",
          "tags": {
            "ip": "X.X.X.X"
          },
          "type": "cloudservers"
        },
        "resource_num": 1,
        "trigger_flag": false,
        "update_time": "2025-12-05T06:07:23.882Z+0800",
        "version": "X.X.X",
        "vul_name": "vulnerability_a",
        "vulnerability": {
          "id": "KB*****5",
          "level": "Medium",
          "reason": "Offline Processing",
          "related": [
            "CVE-*****37"
          ],
          "repair_severity": 2,
          "solution": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches.",
          "status": 4,
          "tags": [],
          "type": 1,
          "url": "Download and install the patch KB*****5.For details, please refer to:https://*****5.Or use Windows Update to install patches."
        },
        "vulnerability_type": {
          "category": "Windows_A",
          "category_en": "Windows_A",
          "category_zh": "Windows_A",
          "id": "2373*****3c",
          "vulnerability_type": "Windows_A",
          "vulnerability_type_en": "Windows_A",
          "vulnerability_type_zh": "Windows_A"
        },
        "workspace_id": "ea95*****55"
      },
      "dataclass_ref": {
        "id": "ee44*****6a",
        "name": ""
      },
      "format_version": 0,
      "id": "KB*****5",
      "project_id": "",
      "update_time": "2025-12-05T06:07:23.882Z+0800",
      "version": 0,
      "workspace_id": ""
    }
  ],
  "message": "",
  "page": 2,
  "size": 10,
  "success": true,
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

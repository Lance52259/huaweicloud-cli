# ListAlerts

This API is used to query the alert list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/alerts/search`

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
    optional    integer    body    The number of records on each page.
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

Run `hcloud SecMaster ListAlerts/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListAlerts/v1 --skeleton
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
hcloud SecMaster ListAlerts/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Total number of alerts.
  size
    integer    Page size.
  page
    integer    Page number.
  success
    boolean    Successful or not.
  data.[N].create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.version
    string    Version of the data source of an alert. The value must be one officially released by the SSA service.
  data.[N].data_object.id
    string    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].data_object.domain_id
    string    ID of the account (domain_id) to whom the data is delivered and hosted.
  data.[N].data_object.region_id
    string    ID of the region where the account to whom the data is delivered and hosted.
  data.[N].data_object.workspace_id
    string    ID of the current workspace.
  data.[N].data_object.labels
    string    Tag (display only).
  data.[N].data_object.environment.vendor_type
    string    Environment provider.
  data.[N].data_object.environment.domain_id
    string    Account ID.
  data.[N].data_object.environment.region_id
    string    Region ID. **global** is returned for global services.
  data.[N].data_object.environment.cross_workspace_id
    string    Source workspace ID before data delivery. In the source workspace, the value is null. After data delivery, the value is the ID of the delegated user.
  data.[N].data_object.environment.project_id
    string    Project ID. The default value is null for global services.
  data.[N].data_object.data_source.source_type
    integer    Data source type. The options are as follows:
    **1**: Cloud service
    **2**: Third-party product
    **3**: Private product
  data.[N].data_object.data_source.domain_id
    string    Account ID to which the data source product belongs.
  data.[N].data_object.data_source.project_id
    string    ID of the project to which the data source product belongs.
  data.[N].data_object.data_source.region_id
    string    Region where the data source product is located. For details about the value range, see "Regions and Endpoints".
  data.[N].data_object.data_source.company_name
    string    Name of the company to which the data source product belongs.
  data.[N].data_object.data_source.product_name
    string    Name of the data source product.
  data.[N].data_object.data_source.product_feature
    string    Name of the feature of the product that detects the incident.
  data.[N].data_object.data_source.product_module
    string    Threat detection model list.
  data.[N].data_object.first_observed_time
    string    First discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.last_observed_time
    string    Latest discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.arrive_time
    string    Receiving time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.title
    string    Alert title.
  data.[N].data_object.description
    string    Alert description.
  data.[N].data_object.source_url
    string    Alert URL, which points to the page of the current incident description in the data source product.
  data.[N].data_object.count
    integer    Incident occurrences.
  data.[N].data_object.confidence
    integer    Incident confidence. Confidence is used to illustrate the accuracy of an identified behavior or problem.
    Value range: 0 to 100. **0** indicates that the confidence is 0%, and **100** indicates that the confidence is 100%.
  data.[N].data_object.severity
    string    Severity level. Value range: Tips | Low | Medium | High | Fatal
    Note:
    **0**: Tips. No threats are found.
    **1**: Low. No actions are required for the threat.
    **2**: Medium. The threat needs to be handled but is not urgent.
    **3**: High. The threat must be handled preferentially.
    **4**: Fatal. The threat must be handled immediately to prevent further damage.
  data.[N].data_object.criticality
    integer    Criticality, which specifies the importance level of the resources involved in an incident.
    Value range: 0 to 100. **0** indicates that the resource is not critical, and **100** indicates that the resource is critical.
  data.[N].data_object.alert_type.category
    string    Category.
  data.[N].data_object.alert_type.alert_type
    string    Alert type.
  data.[N].data_object.network_list.[N].direction
    string    Direction. The value can be **IN** or **OUT**.
  data.[N].data_object.network_list.[N].protocol
    string    Protocol, including Layer 7 and Layer 4 protocols.
    Reference: IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  data.[N].data_object.network_list.[N].src_ip
    string    Source IP address.
  data.[N].data_object.network_list.[N].src_port
    integer    Source port. Value range: 0 - 65535.
  data.[N].data_object.network_list.[N].src_domain
    string    Source domain name.
  data.[N].data_object.network_list.[N].src_geo.latitude
    number    Latitude.
  data.[N].data_object.network_list.[N].src_geo.longitude
    number    Longitude.
  data.[N].data_object.network_list.[N].src_geo.city_code
    string    City Code.
  data.[N].data_object.network_list.[N].src_geo.country_code
    string    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  data.[N].data_object.network_list.[N].dest_ip
    string    Destination IP address.
  data.[N].data_object.network_list.[N].dest_port
    string    Destination port. Value range: 0 to 65535.
  data.[N].data_object.network_list.[N].dest_domain
    string    Destination domain name.
  data.[N].data_object.network_list.[N].dest_geo.latitude
    number    Latitude.
  data.[N].data_object.network_list.[N].dest_geo.longitude
    number    Longitude.
  data.[N].data_object.network_list.[N].dest_geo.city_code
    string    City Code.
  data.[N].data_object.network_list.[N].dest_geo.country_code
    string    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  data.[N].data_object.resource_list.[N].id
    string    Cloud service resource ID.
  data.[N].data_object.resource_list.[N].name
    string    Resource name.
  data.[N].data_object.resource_list.[N].type
    string    Resource type. Value range: **cloudservers**: cloud servers; **servers**: servers; **vm**: VMs; **pm**: physical servers; **instances**: instances; **publicips**: public IP addresses; **ip**: IP addresses; **website**: websites; **vpcs**: VPCs; **securityGroups**: security groups; and **device**: devices
  data.[N].data_object.resource_list.[N].provider
    string    Cloud service name, which is the same as the **provider** field in the RMS service.
  data.[N].data_object.resource_list.[N].region_id
    string    Region. Enter the value based on the cloud region ID.
  data.[N].data_object.resource_list.[N].domain_id
    string    ID of the account to which the resource belongs, in UUID format.
  data.[N].data_object.resource_list.[N].project_id
    string    ID of the project to which the resource belongs, in UUID format.
  data.[N].data_object.resource_list.[N].ep_id
    string    Enterprise project ID.
  data.[N].data_object.resource_list.[N].ep_name
    string    Enterprise project name.
  data.[N].data_object.resource_list.[N].tags
    object    Resource tags.
    1. A maximum of 50 key-value pairs are supported.
    2. The value can contain a maximum of 255 characters. Only letters, digits, spaces, and special characters (+, -, =, ., _, :, /,@) are allowed.
  data.[N].data_object.remediation.recommendation
    string    Recommended solution.
  data.[N].data_object.remediation.url
    string    URL, which points to the general handling details for the incident. The URL must be accessible from the public network with no credentials required.
  data.[N].data_object.verification_state
    string    Verification status, which identifies the accuracy of the incident. The options are as follows:
    **Unknown**: The incident is unknown.
    **True_Positive**: The incident is confirmed.
    **False_Positive**: The incident is a false positive.
    The default value is **Unknown**.
  data.[N].data_object.handle_status
    string    Incident handling status. The options are as follows:
    **Open**: Default status.
    **Block**
    **Closed**
    The default value is **Open**.
  data.[N].data_object.sla
    string    Closure time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.close_time
    string    Closure time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.ipdrr_phase
    string    Period/Handling phase No.
    **Preparation**: Preparation stage. **Detection and Analysis**: Detection and analysis stage. **Contain, Eradication& Recovery**: Containment, eradication, and recovery stage. **Post-Incident-Activity**: Post-incident activity stage.
  data.[N].data_object.simulation
    string    Debugging field.
  data.[N].data_object.actor
    string    Alert investigator.
  data.[N].data_object.owner
    string    Owner and service owner.
  data.[N].data_object.creator
    string    Creator.
  data.[N].data_object.close_reason
    string    Closure reason.
    False detection
    Resolved
    Repeated
    Other
  data.[N].data_object.close_comment
    string    Comment for the closure.
  data.[N].data_object.alert_list.[N]
    array<string>    Alert ID.
  data.[N].data_object.incident_list.[N]
    array<string>    Incident ID.
  data.[N].data_object.indicator_list.[N]
    array<string>    Indicator ID.
  data.[N].data_object.malware.malware_family
    string    Malicious family.
  data.[N].data_object.malware.malware_class
    string    Malware classification.
  data.[N].data_object.system_info
    object    System information.
  data.[N].data_object.process.[N].process_name
    string    Process name.
  data.[N].data_object.process.[N].process_path
    string    Path of the process execution file.
  data.[N].data_object.process.[N].process_pid
    integer    Process ID.
  data.[N].data_object.process.[N].process_uid
    integer    User ID associated with the process.
  data.[N].data_object.process.[N].process_cmdline
    string    Process command line.
  data.[N].data_object.process.[N].process_parent_name
    string    Parent process name.
  data.[N].data_object.process.[N].process_parent_path
    string    Path of the parent process execution file.
  data.[N].data_object.process.[N].process_parent_pid
    integer    Parent process ID.
  data.[N].data_object.process.[N].process_parent_uid
    integer    User ID associated with the parent process.
  data.[N].data_object.process.[N].process_parent_cmdline
    string    Parent process command line.
  data.[N].data_object.process.[N].process_child_name
    string    Subprocess name.
  data.[N].data_object.process.[N].process_child_path
    string    Path of the subprocess execution file.
  data.[N].data_object.process.[N].process_child_pid
    integer    Subprocess ID.
  data.[N].data_object.process.[N].process_child_uid
    integer    User ID associated with the subprocess.
  data.[N].data_object.process.[N].process_child_cmdline
    string    Subprocess command line.
  data.[N].data_object.process.[N].process_launche_time
    string    Process start time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.process.[N].process_terminate_time
    string    Process end time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].data_object.user_info.[N].user_id
    string    User ID (UID).
  data.[N].data_object.user_info.[N].user_name
    string    Username.
  data.[N].data_object.file_info.[N].file_path
    string    File path/name.
  data.[N].data_object.file_info.[N].file_content
    string    File content.
  data.[N].data_object.file_info.[N].file_new_path
    string    New file path/name.
  data.[N].data_object.file_info.[N].file_hash
    string    File hashes.
  data.[N].data_object.file_info.[N].file_md5
    string    File MD5 value.
  data.[N].data_object.file_info.[N].file_sha256
    string    SHA256 value of the file.
  data.[N].data_object.file_info.[N].file_attr
    string    File attributes.
  data.[N].data_object.origin_id
    string    Original ID of the alert incident. The value can contain a maximum of 128 characters.
  data.[N].data_object.ttd
    integer    Detection time. Unit: minute.
  data.[N].data_object.ttr
    integer    Response time. Unit: minute.
  data.[N].data_object.is_auto_closed
    string    Auto close status. The value can be:
    **AutoClosed**: SOAR is automatically closed.
    **Manual**: It is closed manually.
  data.[N].data_object.system_alert_table
    object    Layout fields in the alerts list.
  data.[N].dataclass_ref.id
    string    Unique identifier of a data class. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].dataclass_ref.name
    string    Data class name.
  data.[N].format_version
    integer    Format version.
  data.[N].id
    string    Unique identifier of an alert. The value is in UUID format and can contain a maximum of 36 characters.
  data.[N].type
    string    Data type. **SIMULATION**: alert; **PLAYBOOK**: playbook; **MANUAL**: manually triggered; **DATA_SOURCE**: external data sources.
  data.[N].project_id
    string    ID of the current project.
  data.[N].update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.[N].version
    integer    Version.
  data.[N].workspace_id
    string    ID of the current workspace.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": [
    {
      "create_time": "2021-01-07T12:20:38.861Z+0800",
      "data_object": {
        "actor": "demo_user_name",
        "alert_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "alert_type": {
          "alert_type": "Rootkit",
          "category": "Malware"
        },
        "arrive_time": "2021-01-07T12:20:38.861Z+0800",
        "close_comment": "no danger",
        "close_reason": "False detection",
        "close_time": "2021-01-07T12:20:38.861Z+0800",
        "confidence": 4,
        "count": 4,
        "create_time": "2021-01-07T12:20:38.861Z+0800",
        "creator": "demo_user_name",
        "criticality": 4,
        "data_source": {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "source_type": 3
        },
        "description": "This is a demo alert",
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "environment": {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "vendor_type": "demo_vendor"
        },
        "file_info": [
          {
            "file_attr": "demo_attr",
            "file_content": "this is test",
            "file_hash": "demo_hash",
            "file_md5": "demo_md5",
            "file_new_path": "/home/test",
            "file_path": "/home/",
            "file_sha256": "demo_sha256"
          }
        ],
        "first_observed_time": "2021-01-07T12:20:38.861Z+0800",
        "handle_status": "Open",
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "incident_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "indicator_list": [
          "909494e3-558e-46b6-a9eb-07a8e18ca62f",
          "909494e3-558e-46b6-a9eb-07a8e18ca62f"
        ],
        "ipdrr_phase": "Preparation",
        "is_auto_closed": "Manual",
        "labels": "xxx",
        "last_observed_time": "2021-01-07T12:20:38.861Z+0800",
        "malware": {
          "malware_class": "demo_class",
          "malware_family": "demo_family"
        },
        "network_list": [
          {
            "dest_domain": "xxx",
            "dest_geo": {
              "latitude": 90,
              "longitude": 180
            },
            "dest_ip": "192.168.0.1",
            "dest_port": "1",
            "direction": "IN",
            "protocol": "TCP",
            "src_domain": "xxx",
            "src_geo": {
              "latitude": 90,
              "longitude": 180
            },
            "src_ip": "192.168.0.1",
            "src_port": "1"
          }
        ],
        "origin_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "owner": "demo_user_name",
        "process": [
          {
            "process_cmdline": "sh /home/test.sh",
            "process_name": "test.sh",
            "process_path": "/home/",
            "process_pid": 123,
            "process_uid": 123
          }
        ],
        "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "remediation": {
          "recommendation": "demo_recommendation",
          "url": "https://xxx"
        },
        "resource_list": [
          {
            "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "ep_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "ep_name": "demo_ep_name",
            "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "name": "demo_resource_name",
            "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "tags": {
              "demo_key": "demo_value"
            },
            "type": "cloudservers"
          }
        ],
        "severity": "Medium",
        "simulation": "false",
        "sla": "2021-01-07T12:20:38.861Z+0800",
        "source_url": "http://xxx",
        "system_info": {},
        "title": "demo_title",
        "ttd": 1,
        "ttr": 1,
        "update_time": "2021-01-07T12:20:38.861Z+0800",
        "user_info": [
          {
            "user_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
            "user_name": "demo_user_name"
          }
        ],
        "verification_state": "True_Positive",
        "version": "1.0",
        "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca620"
      },
      "dataclass_ref": {
        "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
        "name": "Alert"
      },
      "format_version": 0,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "update_time": "2021-01-07T12:20:38.861Z+0800",
      "version": 0,
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
    }
  ],
  "message": "message",
  "page": 0,
  "size": 1,
  "success": true,
  "total": 41
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

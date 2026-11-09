# CreateIncident

This API is used to create an incident.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/incidents`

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
  --data_object.actor
    optional    string    body    Incident investigator.
  --data_object.arrive_time
    optional    string    body    Receiving time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.close_comment
    optional    string    body    Comment for the closure.
  --data_object.close_reason
    optional    string    body    Closure reason.
    False detection
    Resolved
    Repeated
    Other
  --data_object.close_time
    optional    string    body    Closure time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.confidence
    optional    integer    body    Incident confidence. Confidence is used to illustrate the accuracy of an identified behavior or problem.
    Value range: 0 to 100. **0** indicates that the confidence is 0%, and **100** indicates that the confidence is 100%.
  --data_object.count
    optional    integer    body    Incident occurrences.
  --data_object.create_time
    optional    string    body    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.creator
    optional    string    body    Creator.
  --data_object.criticality
    optional    integer    body    Criticality, which specifies the importance level of the resources involved in an incident.
    Value range: 0 to 100. **0** indicates that the resource is not critical, and **100** indicates that the resource is critical.
  --data_object.data_source.company_name
    optional    string    body    Name of the company to which the data source product belongs.
  --data_object.data_source.domain_id
    optional    string    body    Account ID to which the data source product belongs.
  --data_object.data_source.product_feature
    optional    string    body    Name of the feature of the product that detects the incident.
  --data_object.data_source.product_module
    optional    string    body    Threat detection model list.
  --data_object.data_source.product_name
    optional    string    body    Name of the data source product.
  --data_object.data_source.project_id
    optional    string    body    ID of the project to which the data source product belongs.
  --data_object.data_source.region_id
    optional    string    body    Region where the data source product is located. For details about the value range, see "Regions and Endpoints".
  --data_object.data_source.source_type
    optional    integer    body    Data source type. The options are as follows:
    **1**: Cloud service
    **2**: Third-party product
    **3**: Private product
  --data_object.description
    optional    string    body    Incident description.
  --data_object.domain_id
    optional    string    body    ID of the account (domain_id) to whom the data is delivered and hosted.
  --data_object.environment.cross_workspace_id
    optional    string    body    Source workspace ID before data delivery. In the source workspace, the value is null. After data delivery, the value is the ID of the delegated user.
  --data_object.environment.domain_id
    optional    string    body    Account ID.
  --data_object.environment.project_id
    optional    string    body    Project ID. The default value is null for global services.
  --data_object.environment.region_id
    optional    string    body    Region ID. **global** is returned for global services.
  --data_object.environment.vendor_type
    optional    string    body    Environment provider.
  --data_object.file_info.[N].file_attr
    optional    string    body    File attributes.
  --data_object.file_info.[N].file_content
    optional    string    body    File content.
  --data_object.file_info.[N].file_hash
    optional    string    body    File hashes.
  --data_object.file_info.[N].file_md5
    optional    string    body    File MD5 value.
  --data_object.file_info.[N].file_new_path
    optional    string    body    New file path/name.
  --data_object.file_info.[N].file_path
    optional    string    body    File path/name.
  --data_object.file_info.[N].file_sha256
    optional    string    body    SHA256 value of the file.
  --data_object.first_observed_time
    optional    string    body    First discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.handle_status
    optional    string    body    Incident handling status. The options are as follows:
    **Open**: Default status.
    **Block**
    **Closed**
    The default value is **Open**.
  --data_object.id
    optional    string    body    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  --data_object.incident_type.category
    optional    string    body    Category.
  --data_object.incident_type.incident_type
    optional    string    body    Incident type.
  --data_object.ipdrr_phase
    optional    string    body    Period/Handling phase No.
    **Preparation**: Preparation stage. **Detection and Analysis**: Detection and analysis stage. **Contain, Eradication& Recovery**: Containment, eradication, and recovery stage. **Post-Incident-Activity**: Post-incident activity stage.
  --data_object.labels
    optional    string    body    Tag (display only).
  --data_object.last_observed_time
    optional    string    body    Latest discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.malware.malware_class
    optional    string    body    Malware classification.
  --data_object.malware.malware_family
    optional    string    body    Malicious family.
  --data_object.network_list.[N].dest_domain
    optional    string    body    Destination domain name.
  --data_object.network_list.[N].dest_geo.city_code
    optional    string    body    City Code.
  --data_object.network_list.[N].dest_geo.country_code
    optional    string    body    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  --data_object.network_list.[N].dest_geo.latitude
    optional    number    body    Latitude.
  --data_object.network_list.[N].dest_geo.longitude
    optional    number    body    Longitude.
  --data_object.network_list.[N].dest_ip
    optional    string    body    Destination IP address.
  --data_object.network_list.[N].dest_port
    optional    string    body    Destination port. Value range: 0 to 65535.
  --data_object.network_list.[N].direction
    optional    string    body    Direction. The value can be **IN** or **OUT**.
  --data_object.network_list.[N].protocol
    optional    string    body    Protocol, including Layer 7 and Layer 4 protocols.
    Reference: IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  --data_object.network_list.[N].src_domain
    optional    string    body    Source domain name.
  --data_object.network_list.[N].src_geo.city_code
    optional    string    body    City Code.
  --data_object.network_list.[N].src_geo.country_code
    optional    string    body    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  --data_object.network_list.[N].src_geo.latitude
    optional    number    body    Latitude.
  --data_object.network_list.[N].src_geo.longitude
    optional    number    body    Longitude.
  --data_object.network_list.[N].src_ip
    optional    string    body    Source IP address.
  --data_object.network_list.[N].src_port
    optional    integer    body    Source port. Value range: 0 - 65535.
  --data_object.owner
    optional    string    body    Owner and service owner.
  --data_object.process.[N].process_child_cmdline
    optional    string    body    Subprocess command line.
  --data_object.process.[N].process_child_name
    optional    string    body    Subprocess name.
  --data_object.process.[N].process_child_path
    optional    string    body    Path of the subprocess execution file.
  --data_object.process.[N].process_child_pid
    optional    integer    body    Subprocess ID.
  --data_object.process.[N].process_child_uid
    optional    integer    body    User ID associated with the subprocess.
  --data_object.process.[N].process_cmdline
    optional    string    body    Process command line.
  --data_object.process.[N].process_launche_time
    optional    string    body    Process start time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.process.[N].process_name
    optional    string    body    Process name.
  --data_object.process.[N].process_parent_cmdline
    optional    string    body    Parent process command line.
  --data_object.process.[N].process_parent_name
    optional    string    body    Parent process name.
  --data_object.process.[N].process_parent_path
    optional    string    body    Path of the parent process execution file.
  --data_object.process.[N].process_parent_pid
    optional    integer    body    Parent process ID.
  --data_object.process.[N].process_parent_uid
    optional    integer    body    User ID associated with the parent process.
  --data_object.process.[N].process_path
    optional    string    body    Path of the process execution file.
  --data_object.process.[N].process_pid
    optional    integer    body    Process ID.
  --data_object.process.[N].process_terminate_time
    optional    string    body    Process end time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.process.[N].process_uid
    optional    integer    body    User ID associated with the process.
  --data_object.region_id
    optional    string    body    ID of the region where the account to whom the data is delivered and hosted.
  --data_object.remediation.recommendation
    optional    string    body    Recommended solution.
  --data_object.remediation.url
    optional    string    body    URL, which points to the general handling details for the incident. The URL must be accessible from the public network with no credentials required.
  --data_object.resource_list.[N].domain_id
    optional    string    body    ID of the account to which the resource belongs, in UUID format.
  --data_object.resource_list.[N].ep_id
    optional    string    body    Enterprise project ID.
  --data_object.resource_list.[N].ep_name
    optional    string    body    Enterprise project name.
  --data_object.resource_list.[N].id
    optional    string    body    Cloud service resource ID.
  --data_object.resource_list.[N].name
    optional    string    body    Resource name.
  --data_object.resource_list.[N].project_id
    optional    string    body    ID of the project to which the resource belongs, in UUID format.
  --data_object.resource_list.[N].provider
    optional    string    body    Cloud service name, which is the same as the **provider** field in the RMS service.
  --data_object.resource_list.[N].region_id
    optional    string    body    Region. Enter the value based on the cloud region ID.
  --data_object.resource_list.[N].tags
    optional    string    body    Resource tags.
    1. A maximum of 50 key-value pairs are supported.
    2. The value can contain a maximum of 255 characters. Only letters, digits, spaces, and special characters (+, -, =, ., _, :, /,@) are allowed.
  --data_object.resource_list.[N].type
    optional    string    body    Resource type. Value range: **cloudservers**: cloud servers; **servers**: servers; **vm**: VMs; **pm**: physical servers; **instances**: instances; **publicips**: public IP addresses; **ip**: IP addresses; **website**: websites; **vpcs**: VPCs; **securityGroups**: security groups; and **device**: devices
  --data_object.severity
    optional    string    body    Severity level. Value range: Tips | Low | Medium | High | Fatal
    Note:
    **0**: Tips. No threats are found.
    **1**: Low. No actions are required for the threat.
    **2**: Medium. The threat needs to be handled but is not urgent.
    **3**: High. The threat must be handled preferentially.
    **4**: Fatal. The threat must be handled immediately to prevent further damage.
  --data_object.simulation
    optional    string    body    Debugging field.
  --data_object.sla
    optional    string    body    Closure time: The deadline by which the incident must be resolved. ISO 8601 format: YYYY-MM-DDTHH:mm:ss.ms+timezone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone UTC+8 is used.
  --data_object.source_url
    optional    string    body    Incident URL, which points to the page displaying the current incident description in the data source product.
  --data_object.system_alert_table
    optional    object    body    Layout fields in the incident list.
  --data_object.system_info
    optional    object    body    System information.
  --data_object.title
    optional    string    body    Incident title.
  --data_object.update_time
    optional    string    body    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  --data_object.user_info.[N].user_id
    optional    string    body    User ID (UID).
  --data_object.user_info.[N].user_name
    optional    string    body    Username.
  --data_object.verification_state
    optional    string    body    Verification status, which identifies the accuracy of the incident. The options are as follows:
    **Unknown**: The incident is unknown
    **True_Positive**: The incident is confirmed.
    **False_Positive**: The incident is a false positive.
    The default value is **Unknown**.
  --data_object.version
    optional    string    body    Version of the incident object. The value must be the one released by the SSA service.
  --data_object.workspace_id
    optional    string    body    ID of the current workspace.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateIncident/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateIncident/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_object": {
      "actor": "Tom",
      "arrive_time": "2022-11-12T14:14:09.098+08:00",
      "close_comment": "False detection.",
      "close_reason": "False detection",
      "close_time": "2022-11-12T14:14:09.098+08:00",
      "confidence": 0,
      "count": 0,
      "create_time": "2023-02-25T12:00:29.623Z+0800",
      "creator": "Tom",
      "criticality": 4,
      "data_source": {
        "company_name": "xxx",
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca623",
        "product_feature": "HIDS",
        "product_module": "hids_module",
        "product_name": "hss",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca626",
        "region_id": "string",
        "source_type": 3
      },
      "description": "description",
      "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca622",
      "environment": {
        "cross_workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca625",
        "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca623",
        "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca626",
        "region_id": "string",
        "vendor_type": "XXXCloud"
      },
      "file_info": [
        {
          "file_attr": "size:1024",
          "file_content": "This is a file",
          "file_hash": "4673448876608239062",
          "file_md5": "bfa89e563d9509fbc5c6503dd50faf2e",
          "file_new_path": "/opt/cloud",
          "file_path": "/opt/cloud",
          "file_sha256": "e758834980d502fbdec9166b9a76aa657728546c838f59f51ae66b1ed32fb16b"
        }
      ],
      "first_observed_time": "2022-11-12T14:14:09.098+08:00",
      "handle_status": "Open",
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
      "incident_type": {
        "category": "Abnormal system behavior.",
        "incident_type": "File/Directory Change"
      },
      "ipdrr_phase": "Preparation",
      "labels": "MyXXX",
      "last_observed_time": "2022-11-12T14:14:09.098+08:00",
      "malware": {
        "malware_class": "Malicious memory occupation.",
        "malware_family": "family"
      },
      "network_list": [
        {
          "dest_domain": "https://xxx",
          "dest_geo": {
            "city_code": "string",
            "country_code": "CN",
            "latitude": 90,
            "longitude": 90
          },
          "dest_ip": "192.168.0.1",
          "dest_port": "3306",
          "direction": "IN",
          "protocol": "TCP",
          "src_domain": "https://xxx",
          "src_geo": {
            "city_code": "string",
            "country_code": "CN",
            "latitude": 90,
            "longitude": 90
          },
          "src_ip": "192.168.0.1",
          "src_port": 3306
        }
      ],
      "owner": "Tom",
      "process": [
        {
          "process_child_cmdline": "cd /opt",
          "process_child_name": "python",
          "process_child_path": "/opt/cloud",
          "process_child_pid": 6789,
          "process_child_uid": 6789,
          "process_cmdline": "cd /opt",
          "process_launche_time": "2022-11-12T14:14:09.098+08:00",
          "process_name": "java",
          "process_parent_cmdline": "cd /opt",
          "process_parent_name": "python",
          "process_parent_path": "/opt/cloud",
          "process_parent_pid": 6789,
          "process_parent_uid": 6789,
          "process_path": "/opt/cloud",
          "process_pid": 6789,
          "process_terminate_time": "2022-11-12T14:14:09.098+08:00",
          "process_uid": 6789
        }
      ],
      "region_id": "909494e3-558e-46b6-a9eb-07a8e18ca623",
      "remediation": {
        "recommendation": "Close",
        "url": "https://xxx"
      },
      "resource_list": [
        {
          "domain_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "ep_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "ep_name": "xxx",
          "id": "058a3b08-a4a4-4fb3-a0ab-6588b6a994da",
          "name": "csb-sa-resource-ecs01",
          "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "provider": "ecs",
          "region_id": "string",
          "tags": "key:value",
          "type": "cloudservers,servers,vm,pm,instances,publicips,ip,website,vpcs,securityGroups,device"
        }
      ],
      "severity": "Tips",
      "simulation": "false",
      "sla": "2023-02-27T20:28:53.001Z+0800",
      "source_url": "https://xxx",
      "system_alert_table": {},
      "system_info": {},
      "title": "[Key file directory change] [HSS] 2023-02-25T15:42:28.165+08:00, server 192.168.0.247 executed a key file directory change.",
      "update_time": "2023-02-27T20:28:53.001Z+0800",
      "user_info": [
        {
          "user_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
          "user_name": "Tom"
        }
      ],
      "verification_state": "Unknown",
      "version": "1.0",
      "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca624"
    }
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
hcloud SecMaster CreateIncident/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  data.create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.version
    string    Version of the incident object. The value must be the one released by the SSA service.
  data.data_object.id
    string    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  data.data_object.domain_id
    string    ID of the account (domain_id) to whom the data is delivered and hosted.
  data.data_object.region_id
    string    ID of the region where the account to whom the data is delivered and hosted.
  data.data_object.workspace_id
    string    ID of the current workspace.
  data.data_object.labels
    string    Tag (display only).
  data.data_object.environment.vendor_type
    string    Environment provider.
  data.data_object.environment.domain_id
    string    Account ID.
  data.data_object.environment.region_id
    string    Region ID. **global** is returned for global services.
  data.data_object.environment.cross_workspace_id
    string    Source workspace ID before data delivery. In the source workspace, the value is null. After data delivery, the value is the ID of the delegated user.
  data.data_object.environment.project_id
    string    Project ID. The default value is null for global services.
  data.data_object.data_source.source_type
    integer    Data source type. The options are as follows:
    **1**: Cloud service
    **2**: Third-party product
    **3**: Private product
  data.data_object.data_source.domain_id
    string    Account ID to which the data source product belongs.
  data.data_object.data_source.project_id
    string    ID of the project to which the data source product belongs.
  data.data_object.data_source.region_id
    string    Region where the data source product is located. For details about the value range, see "Regions and Endpoints".
  data.data_object.data_source.company_name
    string    Name of the company to which the data source product belongs.
  data.data_object.data_source.product_name
    string    Name of the data source product.
  data.data_object.data_source.product_feature
    string    Name of the feature of the product that detects the incident.
  data.data_object.data_source.product_module
    string    Threat detection model list.
  data.data_object.first_observed_time
    string    First discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.last_observed_time
    string    Latest discovery time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.create_time
    string    Recording time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.arrive_time
    string    Receiving time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.title
    string    Incident title.
  data.data_object.description
    string    Incident description.
  data.data_object.source_url
    string    Incident URL, which points to the page displaying the current incident description in the data source product.
  data.data_object.count
    integer    Incident occurrences.
  data.data_object.confidence
    integer    Incident confidence. Confidence is used to illustrate the accuracy of an identified behavior or problem.
    Value range: 0 to 100. **0** indicates that the confidence is 0%, and **100** indicates that the confidence is 100%.
  data.data_object.severity
    string    Severity level. Value range: Tips | Low | Medium | High | Fatal
    Note:
    **0**: Tips. No threats are found.
    **1**: Low. No actions are required for the threat.
    **2**: Medium. The threat needs to be handled but is not urgent.
    **3**: High. The threat must be handled preferentially.
    **4**: Fatal. The threat must be handled immediately to prevent further damage.
  data.data_object.criticality
    integer    Criticality, which specifies the importance level of the resources involved in an incident.
    Value range: 0 to 100. **0** indicates that the resource is not critical, and **100** indicates that the resource is critical.
  data.data_object.incident_type.category
    string    Category.
  data.data_object.incident_type.incident_type
    string    Incident type.
  data.data_object.network_list.[N].direction
    string    Direction. The value can be **IN** or **OUT**.
  data.data_object.network_list.[N].protocol
    string    Protocol, including Layer 7 and Layer 4 protocols.
    Reference: IANA registered name
    https://www.iana.org/assignments/protocol-numbers/protocol-numbers.xhtml
  data.data_object.network_list.[N].src_ip
    string    Source IP address.
  data.data_object.network_list.[N].src_port
    integer    Source port. Value range: 0 - 65535.
  data.data_object.network_list.[N].src_domain
    string    Source domain name.
  data.data_object.network_list.[N].src_geo.latitude
    number    Latitude.
  data.data_object.network_list.[N].src_geo.longitude
    number    Longitude.
  data.data_object.network_list.[N].src_geo.city_code
    string    City Code.
  data.data_object.network_list.[N].src_geo.country_code
    string    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  data.data_object.network_list.[N].dest_ip
    string    Destination IP address.
  data.data_object.network_list.[N].dest_port
    string    Destination port. Value range: 0 to 65535.
  data.data_object.network_list.[N].dest_domain
    string    Destination domain name.
  data.data_object.network_list.[N].dest_geo.latitude
    number    Latitude.
  data.data_object.network_list.[N].dest_geo.longitude
    number    Longitude.
  data.data_object.network_list.[N].dest_geo.city_code
    string    City Code.
  data.data_object.network_list.[N].dest_geo.country_code
    string    Country code. For details, see ISO 3166-1 alpha-2. For example, CN|US|DE|IT|SG.
  data.data_object.resource_list.[N].id
    string    Cloud service resource ID.
  data.data_object.resource_list.[N].name
    string    Resource name.
  data.data_object.resource_list.[N].type
    string    Resource type. Value range: **cloudservers**: cloud servers; **servers**: servers; **vm**: VMs; **pm**: physical servers; **instances**: instances; **publicips**: public IP addresses; **ip**: IP addresses; **website**: websites; **vpcs**: VPCs; **securityGroups**: security groups; and **device**: devices
  data.data_object.resource_list.[N].provider
    string    Cloud service name, which is the same as the **provider** field in the RMS service.
  data.data_object.resource_list.[N].region_id
    string    Region. Enter the value based on the cloud region ID.
  data.data_object.resource_list.[N].domain_id
    string    ID of the account to which the resource belongs, in UUID format.
  data.data_object.resource_list.[N].project_id
    string    ID of the project to which the resource belongs, in UUID format.
  data.data_object.resource_list.[N].ep_id
    string    Enterprise project ID.
  data.data_object.resource_list.[N].ep_name
    string    Enterprise project name.
  data.data_object.resource_list.[N].tags
    string    Resource tags.
    1. A maximum of 50 key-value pairs are supported.
    2. The value can contain a maximum of 255 characters. Only letters, digits, spaces, and special characters (+, -, =, ., _, :, /,@) are allowed.
  data.data_object.remediation.recommendation
    string    Recommended solution.
  data.data_object.remediation.url
    string    URL, which points to the general handling details for the incident. The URL must be accessible from the public network with no credentials required.
  data.data_object.verification_state
    string    Verification status, which identifies the accuracy of the incident. The options are as follows:
    **Unknown**: The incident is unknown
    **True_Positive**: The incident is confirmed.
    **False_Positive**: The incident is a false positive.
    The default value is **Unknown**.
  data.data_object.handle_status
    string    Incident handling status. The options are as follows:
    **Open**: Default status.
    **Block**
    **Closed**
    The default value is **Open**.
  data.data_object.sla
    string    Closure time: The deadline by which the incident must be resolved. ISO 8601 format: YYYY-MM-DDTHH:mm:ss.ms+timezone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone UTC+8 is used.
  data.data_object.update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.close_time
    string    Closure time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.ipdrr_phase
    string    Period/Handling phase No.
    **Preparation**: Preparation stage. **Detection and Analysis**: Detection and analysis stage. **Contain, Eradication& Recovery**: Containment, eradication, and recovery stage. **Post-Incident-Activity**: Post-incident activity stage.
  data.data_object.simulation
    string    Debugging field.
  data.data_object.actor
    string    Incident investigator.
  data.data_object.owner
    string    Owner and service owner.
  data.data_object.creator
    string    Creator.
  data.data_object.close_reason
    string    Closure reason.
    False detection
    Resolved
    Repeated
    Other
  data.data_object.close_comment
    string    Comment for the closure.
  data.data_object.malware.malware_family
    string    Malicious family.
  data.data_object.malware.malware_class
    string    Malware classification.
  data.data_object.system_info
    object    System information.
  data.data_object.process.[N].process_name
    string    Process name.
  data.data_object.process.[N].process_path
    string    Path of the process execution file.
  data.data_object.process.[N].process_pid
    integer    Process ID.
  data.data_object.process.[N].process_uid
    integer    User ID associated with the process.
  data.data_object.process.[N].process_cmdline
    string    Process command line.
  data.data_object.process.[N].process_parent_name
    string    Parent process name.
  data.data_object.process.[N].process_parent_path
    string    Path of the parent process execution file.
  data.data_object.process.[N].process_parent_pid
    integer    Parent process ID.
  data.data_object.process.[N].process_parent_uid
    integer    User ID associated with the parent process.
  data.data_object.process.[N].process_parent_cmdline
    string    Parent process command line.
  data.data_object.process.[N].process_child_name
    string    Subprocess name.
  data.data_object.process.[N].process_child_path
    string    Path of the subprocess execution file.
  data.data_object.process.[N].process_child_pid
    integer    Subprocess ID.
  data.data_object.process.[N].process_child_uid
    integer    User ID associated with the subprocess.
  data.data_object.process.[N].process_child_cmdline
    string    Subprocess command line.
  data.data_object.process.[N].process_launche_time
    string    Process start time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.process.[N].process_terminate_time
    string    Process end time. The format is ISO 8601: YYYY-MM-DDTHH:mm:ss.ms+Time zone. Time zone refers to where the incident occurred. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.data_object.user_info.[N].user_id
    string    User ID (UID).
  data.data_object.user_info.[N].user_name
    string    Username.
  data.data_object.file_info.[N].file_path
    string    File path/name.
  data.data_object.file_info.[N].file_content
    string    File content.
  data.data_object.file_info.[N].file_new_path
    string    New file path/name.
  data.data_object.file_info.[N].file_hash
    string    File hashes.
  data.data_object.file_info.[N].file_md5
    string    File MD5 value.
  data.data_object.file_info.[N].file_sha256
    string    SHA256 value of the file.
  data.data_object.file_info.[N].file_attr
    string    File attributes.
  data.data_object.system_alert_table
    object    Layout fields in the incident list.
  data.dataclass_ref.id
    string    Unique identifier of a data class. The value is in UUID format and can contain a maximum of 36 characters.
  data.dataclass_ref.name
    string    Data class name.
  data.format_version
    integer    Format version.
  data.id
    string    Unique identifier of an incident. The value is in UUID format and can contain a maximum of 36 characters.
  data.project_id
    string    ID of the current project.
  data.update_time
    string    Update time, in the ISO 8601 format of "YYYY-MM-DDTHH:mm:ss.ms+Time zone". Time zone refers to where the alert was generated. If this parameter cannot be parsed, the default time zone GMT+8 is used.
  data.version
    integer    Version.
  data.workspace_id
    string    ID of the current workspace.
  data.type
    string    Data type. **SIMULATION**: alert; **PLAYBOOK**: playbook; **MANUAL**: manually triggered; **DATA_SOURCE**: external data sources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": {
    "create_time": "2021-01-07T12:20:38.861Z+0800",
    "data_object": {
      "actor": "demo_user_name",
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
      "description": "This is a demo incident",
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
      "incident_type": {
        "category": "Malware",
        "incident_type": "Rootkit"
      },
      "ipdrr_phase": "Preparation",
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
      "name": "Incident"
    },
    "format_version": 0,
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "update_time": "2021-01-07T12:20:38.861Z+0800",
    "version": 0,
    "workspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f"
  },
  "message": "message"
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

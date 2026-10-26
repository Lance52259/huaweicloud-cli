# ListLaunchTemplateVersions

Filter and query the version information of the startup template from the database based on user request conditions, and support filtering by image_id and flavor_id.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/launch-template-versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_id
    optional    string    query    flavor id
  --image_id
    optional    string    query    image id
  --launch_template_id
    optional    string    query    template id
  --limit
    optional    integer    query    max number of resources to return
  --marker
    optional    string    query    next page resource index id
  --version
    optional    array<integer>    query    version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListLaunchTemplateVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListLaunchTemplateVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "flavor_id": "value",
    "image_id": "value",
    "launch_template_id": "value",
    "limit": 1,
    "marker": "value",
    "version": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListLaunchTemplateVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  launch_template_versions.[N].template_data.flavor_id
    string    Specification ID
  launch_template_versions.[N].template_data.name
    string    Name
  launch_template_versions.[N].template_data.description
    string    Description
  launch_template_versions.[N].template_data.availability_zone_id
    string    AZ
  launch_template_versions.[N].template_data.enterprise_project_id
    string    Enterprise Project ID
  launch_template_versions.[N].template_data.auto_recovery
    boolean    Enable auto recovery
  launch_template_versions.[N].template_data.os_profile.key_name
    string    Key name
  launch_template_versions.[N].template_data.os_profile.user_data
    string    Injection script, which may cause large requests and affect the virtual machine table. 1. Conflict with password usage 2. Issue with excessively large text.
  launch_template_versions.[N].template_data.os_profile.iam_agency_name
    string    Agency name. Multiple agencies are actually required.
  launch_template_versions.[N].template_data.os_profile.enable_monitoring_service
    boolean    Enable host monitoring service
  launch_template_versions.[N].template_data.security_group_ids.[N]
    array<string>    Security group ID list. Applied to all network interfaces.
  launch_template_versions.[N].template_data.network_interfaces.[N].virsubnet_id
    string    Subnet ID
  launch_template_versions.[N].template_data.network_interfaces.[N].attachment.device_index
    integer    Load order, 0 represents the primary network card
  launch_template_versions.[N].template_data.block_device_mappings.[N].source_id
    string    Virtual machine volume data source type, blank or image_id
  launch_template_versions.[N].template_data.block_device_mappings.[N].source_type
    string    Volume device source type
  launch_template_versions.[N].template_data.block_device_mappings.[N].encrypted
    boolean    Whether encryption is enabled
  launch_template_versions.[N].template_data.block_device_mappings.[N].cmk_id
    string    Key ID
  launch_template_versions.[N].template_data.block_device_mappings.[N].volume_type
    string    Volume type
  launch_template_versions.[N].template_data.block_device_mappings.[N].volume_size
    integer    Volume size
  launch_template_versions.[N].template_data.block_device_mappings.[N].attachment.boot_index
    integer    The mounting order of the disk on the virtual machine, 0 indicates the boot disk
  launch_template_versions.[N].template_data.block_device_mappings.[N].attachment.delete_on_termination
    boolean    Whether the volume is released together with the instance. By default, the system disk is set to true to be released with the instance, and the data disk is set to false to not be released with the instance.
  launch_template_versions.[N].template_data.market_options.market_type
    string    Billing type
  launch_template_versions.[N].template_data.market_options.spot_options.spot_price
    number    Specifies the highest price per hour you accept for a spot ECS.
  launch_template_versions.[N].template_data.market_options.spot_options.block_duration_minutes
    integer    The duration of the purchased bidding instance
  launch_template_versions.[N].template_data.market_options.spot_options.instance_interruption_behavior
    string    The bidding instance interruption policy currently supports immediate.
  launch_template_versions.[N].template_data.internet_access.publicip.publicip_type
    string    Elastic Public IP Type
  launch_template_versions.[N].template_data.internet_access.publicip.charging_mode
    string    Elastic Public IP billing type
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.share_type
    string    Bandwidth type
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.size
    integer    Bandwidth size
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.charge_mode
    string    charge mode
  launch_template_versions.[N].template_data.internet_access.publicip.bandwidth.id
    string    Bandwidth ID, When creating an elastic IP of the WHOLE type, you can specify the previously created shared bandwidth.
  launch_template_versions.[N].template_data.internet_access.publicip.delete_on_termination
    boolean    Is the EIP released together with the instance
  launch_template_versions.[N].template_data.metadata.{*}
    string    -
  launch_template_versions.[N].template_data.tag_options.[N].tags.[N].key
    string    key
  launch_template_versions.[N].template_data.tag_options.[N].tags.[N].value
    string    value
  launch_template_versions.[N].version_number
    integer    Version number
  launch_template_versions.[N].version_id
    string    Version ID
  launch_template_versions.[N].version_description
    string    Version description
  launch_template_versions.[N].created_at
    string    Creation time
  launch_template_versions.[N].launch_template_id
    string    Template ID
  page_info.next_marker
    string    -
  page_info.previous_marker
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "launch_template_versions": [
    {
      "created_at": "XXXXX-XX-XX",
      "launch_template_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "template_data": {
        "auto_recovery": false,
        "availability_zone_id": "az1.dc1",
        "block_device_mappings": [
          {
            "attachment": {
              "boot_index": 0,
              "delete_on_termination": false
            },
            "cmk_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
            "encrypted": false,
            "source_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
            "source_type": "image",
            "volume_size": 40,
            "volume_type": "SATA"
          }
        ],
        "description": "test server",
        "enterprise_project_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
        "flavor_id": "c1.2xlarge.2",
        "internet_access": {
          "publicip": {
            "bandwidth": {
              "charge_mode": "traffic",
              "id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
              "share_type": "PER",
              "size": 2
            },
            "charging_mode": "postPaid",
            "delete_on_termination": false,
            "publicip_type": "5_bgp"
          }
        },
        "market_options": {
          "market_type": "postpaid",
          "spot_options": {
            "block_duration_minutes": 60,
            "instance_interruption_behavior": "immediate",
            "spot_price": 3.5
          }
        },
        "metadata": {
          "{*}": "string"
        },
        "name": "new-server",
        "network_interfaces": [
          {
            "attachment": {
              "device_index": 0
            },
            "virsubnet_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
          }
        ],
        "os_profile": {
          "enable_monitoring_service": false,
          "iam_agency_name": "new-agency",
          "key_name": "new-key",
          "user_data": "XXXXXXXXXXXXXXXX"
        },
        "security_group_ids": [
          "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
        ],
        "tag_options": [
          {
            "tags": [
              {
                "key": "tag-key",
                "value": "tag-value"
              }
            ]
          }
        ]
      },
      "version_description": "this template version is used for XXXXXX",
      "version_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "version_number": 2
    }
  ],
  "page_info": {
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

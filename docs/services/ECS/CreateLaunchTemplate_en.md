# CreateLaunchTemplate

Creates a launch template. A new template will be created, and a version with version number 1 will be generated as the default version.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/launch-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --launch_template.name
    required    string    body    Template name
  --dry_run
    optional    boolean    body    Preliminary check, only verifies basic information such as permissions.
  --launch_template.description
    optional    string    body    Template description
  --launch_template.template_data.auto_recovery
    optional    boolean    body    Enable auto recovery
  --launch_template.template_data.availability_zone_id
    optional    string    body    AZ
  --launch_template.template_data.block_device_mappings.[N].attachment.boot_index
    optional    integer    body    The mounting order of the disk on the virtual machine, 0 indicates the boot disk
  --launch_template.template_data.block_device_mappings.[N].attachment.delete_on_termination
    optional    boolean    body    Whether the volume is released together with the instance. By default, the system disk is set to true to be released with the instance, and the data disk is set to false to not be released with the instance.
  --launch_template.template_data.block_device_mappings.[N].cmk_id
    optional    string    body    Key ID
  --launch_template.template_data.block_device_mappings.[N].encrypted
    optional    boolean    body    Whether encryption is enabled
  --launch_template.template_data.block_device_mappings.[N].source_id
    optional    string    body    Virtual machine volume data source type, blank or image_id
  --launch_template.template_data.block_device_mappings.[N].source_type
    optional    string    body    Volume device source type
  --launch_template.template_data.block_device_mappings.[N].volume_size
    optional    integer    body    Volume size
  --launch_template.template_data.block_device_mappings.[N].volume_type
    optional    string    body    Volume type
  --launch_template.template_data.description
    optional    string    body    Description
  --launch_template.template_data.enterprise_project_id
    optional    string    body    Enterprise Project ID
  --launch_template.template_data.flavor_id
    optional    string    body    Specification ID
  --launch_template.template_data.internet_access.publicip.bandwidth.charge_mode
    optional    string    body    charge mode
  --launch_template.template_data.internet_access.publicip.bandwidth.id
    optional    string    body    Bandwidth ID, When creating an elastic IP of the WHOLE type, you can specify the previously created shared bandwidth.
  --launch_template.template_data.internet_access.publicip.bandwidth.share_type
    optional    string    body    Bandwidth type
  --launch_template.template_data.internet_access.publicip.bandwidth.size
    optional    integer    body    Bandwidth size
  --launch_template.template_data.internet_access.publicip.charging_mode
    optional    string    body    Elastic Public IP billing type
  --launch_template.template_data.internet_access.publicip.delete_on_termination
    optional    boolean    body    Is the EIP released together with the instance
  --launch_template.template_data.internet_access.publicip.publicip_type
    optional    string    body    Elastic Public IP Type
  --launch_template.template_data.market_options.market_type
    optional    string    body    Billing type
  --launch_template.template_data.market_options.spot_options.block_duration_minutes
    optional    integer    body    The duration of the purchased bidding instance
  --launch_template.template_data.market_options.spot_options.instance_interruption_behavior
    optional    string    body    The bidding instance interruption policy currently supports immediate.
  --launch_template.template_data.market_options.spot_options.spot_price
    optional    number    body    Specifies the highest price per hour you accept for a spot ECS.
  --launch_template.template_data.metadata.{*}
    optional    string    body    -
  --launch_template.template_data.name
    optional    string    body    Name
  --launch_template.template_data.network_interfaces.[N].attachment.device_index
    optional    integer    body    Load order, 0 represents the primary network card
  --launch_template.template_data.network_interfaces.[N].virsubnet_id
    optional    string    body    Subnet ID
  --launch_template.template_data.os_profile.enable_monitoring_service
    optional    boolean    body    Enable host monitoring service
  --launch_template.template_data.os_profile.iam_agency_name
    optional    string    body    Agency name. Multiple agencies are actually required.
  --launch_template.template_data.os_profile.key_name
    optional    string    body    Key name
  --launch_template.template_data.os_profile.user_data
    optional    string    body    Injection script, which may cause large requests and affect the virtual machine table. 1. Conflict with password usage 2. Issue with excessively large text.
  --launch_template.template_data.security_group_ids.[N]
    optional    array<string>    body    Security group ID list. Applied to all network interfaces.
  --launch_template.template_data.tag_options.[N].tags.[N].key
    optional    string    body    key
  --launch_template.template_data.tag_options.[N].tags.[N].value
    optional    string    body    value
  --launch_template.version_description
    optional    string    body    Description of the first version of the template
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS CreateLaunchTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS CreateLaunchTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": false,
    "launch_template": {
      "description": "this template is used for ...",
      "name": "new-template",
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
          "{*}": "value"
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
          {}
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
      "version_description": "this template version is used for ..."
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS CreateLaunchTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  launch_template_id
    string    Template ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "launch_template_id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

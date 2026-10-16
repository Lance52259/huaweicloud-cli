# ListServers

List imetal servers

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records on each page for pagination query. The maximum value is **1000**.
    
    Default value:
    If this parameter is not set or is set to a value less than 10, the default value **10** is used.
    If the value is greater than 1,000, the default value **1000** is used.
  --manage_state
    optional    string    query    Server management status.
  --marker
    optional    string    query    ID of the last record on the previous page.
```

## Examples

```bash
hcloud CloudDC ListServers --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].id
    string    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
  servers.[N].name
    string    Resource Name Type
  servers.[N].project_id
    string    project id
  servers.[N].domain_id
    string    domain id
  servers.[N].manage_state
    string    Server management status.
    - onboard: The server has been provisioned and delivered, and the LLD design has been completed. 
    - ready: The server is ready. It has completed the transfer-to-maintenance acceptance and is available for users.
    - in-use: The server is using now.
    - offboarding: The server is being removed.
    
    
    ```mermaid
    stateDiagram-v2
       
    + [*] --> onboard: The LLD design is complete.
    + onboard --> ready: The hardware has been installed, network has been commissioned, and the server has been initialized.
    + ready --> in-use: The server is using now.
    + ready --> offboarding: A request is sent for removing the server.
    
    + in_use --> ready : The server is ready.
    + in_use --> offboarding : The server is being removed.
    + offboarding --> [*] : The server is removed.
    state "in-use" as in_use
    ```
  servers.[N].frozen_state
    integer    -
  servers.[N].power_state
    string    Power supply status.
    1. on
    Description: The power of a node is turned on, the hardware is powered on, and the OS is running or can be started normally. The node can execute computing tasks and provide services for upper-layer applications.
    Example scenario: After a user creates and activates a node in Ironic or powers on a node, the **power_state** value of the node changes to **power on**.
    2. off
    Description: The power of a node is turned off, the power supply to the hardware is cut off, and all components are not working. The node cannot execute any computing tasks.
    Example scenario: When a node is under maintenance or is no longer used, the administrator can power off the node. In this case, **power_state** is **power off**.
    
    Status transition.
    The **power_state** value changes according to different operations and events. The common status transition process is as follows:
    1. Power-on process: off > on
    2. Power-off process: on > off
    3. Reboot process: on > off > on
  servers.[N].operation_state
    string    -
  servers.[N].health_state
    string    Hardware health status.
    OK
    Warning
    Critical
    Unknown
  servers.[N].onboard_time
    string    Provisioning time.
  servers.[N].location.dc
    string    Name of the equipment room where a server is located.
  servers.[N].location.rack
    string    Name of the intelligent rack where a server is located.
  servers.[N].location.unit
    string    The U position of a server.
  servers.[N].hardware_attributes.sn
    string    serial number
  servers.[N].hardware_attributes.manufacturer
    string    Manufacturer.
  servers.[N].hardware_attributes.model
    string    Model.
  servers.[N].hardware_attributes.main_board_manufacturer
    string    Mainboard vendor.
  servers.[N].hardware_attributes.main_board_serial_number
    string    Mainboard serial number
  servers.[N].tags.[N].key
    string    Tag key. The value can contain up to 128 characters.
    The key must comply with the Huawei character set specifications.
  servers.[N].tags.[N].value
    string    Value. Each value can contain up to 255 characters.
  servers.[N].error.error_code
    string    Error code.
  servers.[N].error.error_msg
    string    Error description.
  servers.[N].error.error_type
    string    Error type.
  page_info.next_marker
    string    Query address of the next page.
  page_info.previous_marker
    string    Query address of the previous page.
  page_info.current_count
    integer    Number of items returned on this page.
  count
    integer    The total number of managed servers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "servers": [
    {
      "domain_id": "string",
      "error": {
        "error_code": "iMetal.00004000",
        "error_msg": "error message",
        "error_type": "create_instance_error"
      },
      "frozen_state": 0,
      "hardware_attributes": {
        "main_board_manufacturer": "string",
        "main_board_serial_number": "string",
        "manufacturer": "string",
        "model": "string",
        "sn": "string"
      },
      "health_state": "OK",
      "id": "01939592-e8fe-7d9b-9332-4589486377a4",
      "location": {
        "dc": "string",
        "rack": "string",
        "unit": "string"
      },
      "manage_state": "onboard",
      "name": "string",
      "onboard_time": "string",
      "operation_state": "power-on-processing",
      "power_state": "on",
      "project_id": "this is a demo",
      "tags": [
        {
          "key": "tag key",
          "value": "tag value"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).

# ShowServerHardwareAttributes

This API is used to obtain hardware details.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/physicalservers/{{id}}/hardware-attributes`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    imetal server id
```

## Examples

```bash
hcloud CloudDC ShowServerHardwareAttributes --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  summary.sn
    string    serial number
  summary.manufacturer
    string    Manufacturer.
  summary.model
    string    Model.
  summary.main_board_manufacturer
    string    Mainboard vendor.
  summary.main_board_serial_number
    string    Mainboard serial number
  memorys.[N].name
    string    Name.
  memorys.[N].capacity_mib
    integer    Total memory capacity in MiB.
  memorys.[N].manufacturer
    string    Manufacturer.
  memorys.[N].memory_device_type
    string    Memory type, which is DDR4 or DDR6.
  memorys.[N].allowed_speed_mhz
    integer    CPU clock speed in MHz.
  memorys.[N].operating_speed_mhz
    integer    Current frequency in MHz.
  memorys.[N].serial_number
    string    Serial number.
  memorys.[N].health
    string    Health status.
  memorys.[N].state
    string    Enabling status.
  memorys.[N].rank_count
    integer    The number of memory ranks.
  memorys.[N].data_width_bits
    integer    Data bandwidth.
  memorys.[N].part_number
    string    Component No.
  memorys.[N].min_voltage_millivolt
    integer    Minimum voltage.
  memorys.[N].bom_number
    string    BOM code.
  memorys.[N].type_detail
    string    Type details.
  memorys.[N].technology
    string    Technology.
  memorys.[N].position
    string    Location.
  processors.[N].name
    string    Processor name.
  processors.[N].manufacturer
    string    Manufacturer.
  processors.[N].model
    string    Processor model.
  processors.[N].total_cores
    integer    The total number of cores of a processor.
  processors.[N].total_enabled_cores
    integer    The number of cores enabled for a processor.
  processors.[N].total_threads
    integer    The total number of threads of a processor.
  processors.[N].total_enabled_threads
    integer    The total number of enabled threads.
  processors.[N].socket
    integer    Slot number of a processor.
  processors.[N].max_speed_mhz
    integer    Maximum CPU clock speed of a processor (unit: MHz).
  processors.[N].temperature
    integer    Temperature of a processor.
  processors.[N].l1_cache_kib
    integer    L1 cache (unit: KiB).
  processors.[N].l2_cache_kib
    integer    L2 cache (unit: KiB).
  processors.[N].l3_cache_kib
    integer    L3 cache (unit: KiB).
  processors.[N].frequency_mhz
    integer    CPU clock speed of a processor.
  processors.[N].other_parameters
    string    Other parameters.
  processors.[N].serial_number
    string    Serial number.
  processors.[N].part_number
    string    CPU part number
  processors.[N].health
    string    Health status.
  processors.[N].state
    string    Status.
  network_adapters.[N].name
    string    Name.
  network_adapters.[N].card_model
    string    Chip model of a network adapter.
  network_adapters.[N].model
    string    Network adapter model.
  network_adapters.[N].manufacturer
    string    Manufacturer of a network adapter.
  network_adapters.[N].card_manufacturer
    string    Chip manufacturer of a network adapter.
  network_adapters.[N].position
    string    Network adapter position.
  network_adapters.[N].slot_number
    integer    Network adapter slot number.
  network_adapters.[N].pcb_version
    string    PCB version of a network adapter.
  network_adapters.[N].driver_name
    string    Driver name of a network adapter.
  network_adapters.[N].driver_version
    string    Driver version of a network adapter.
  network_adapters.[N].associated_resource
    string    Associated resource of a network adapter.
  network_adapters.[N].firmware_version
    string    Firmware version of a network adapter.
  network_adapters.[N].health
    string    Health status.
  network_adapters.[N].network_ports.[N].physical_port_number
    string    Physical port number of a network port.
  network_adapters.[N].network_ports.[N].link_status
    string    Physical connection status of a network port.
  network_adapters.[N].network_ports.[N].associated_network_addresses
    string    Network address of a network port.
  network_adapters.[N].network_ports.[N].active_link_technology
    string    Network protocol of a network port.
  network_adapters.[N].network_ports.[N].port_type
    string    Network port type.
  network_adapters.[N].network_ports.[N].port_max_speed
    string    Maximum rate of a network port.
  network_adapters.[N].network_ports.[N].firmware_package_version
    string    Firmware version of a network port.
  network_adapters.[N].network_ports.[N].bdf
    string    BDF of a network port.
  network_adapters.[N].network_ports.[N].auto_neg
    string    Protocol.
  network_adapters.[N].network_ports.[N].permanent_mac_address
    string    permanent mac address
  fans.[N].name
    string    Name.
  fans.[N].model
    string    Model.
  fans.[N].reading
    integer    Rotation speed.
  fans.[N].reading_units
    string    Speed unit.
  fans.[N].part_number
    string    Firmware code.
  fans.[N].speed_ratio
    integer    Speed ratio.
  fans.[N].status.state
    string    Hardware enabling status.
    Enabled
    Unenabled
    Unknown
  fans.[N].status.health
    string    Hardware health status.
    OK
    Warning
    Critical
    Unknown
  powers.[N].name
    string    Power supply name.
  powers.[N].slot_number
    integer    Slot number.
  powers.[N].model
    string    Model.
  powers.[N].manufacturer
    string    Vendor.
  powers.[N].power_supply_type
    string    Input mode.
  powers.[N].power_capacity_watts
    integer    Rated power.
  powers.[N].line_input_voltage
    integer    Input voltage.
  powers.[N].output_voltage
    integer    Output voltage.
  powers.[N].protocol
    string    Protocol.
  powers.[N].active_standby
    string    Active/Standby mode.
  powers.[N].part_number
    string    Component No.
  powers.[N].serial_number
    string    Serial number.
  powers.[N].firmware_version
    string    Firmware version.
  powers.[N].status.state
    string    Hardware enabling status.
    Enabled
    Unenabled
    Unknown
  powers.[N].status.health
    string    Hardware health status.
    OK
    Warning
    Critical
    Unknown
  storage_controllers.[N].name
    string    Name.
  storage_controllers.[N].model
    string    Model.
  storage_controllers.[N].manufacturer
    string    Manufacturer.
  storage_controllers.[N].state
    string    Status.
  storage_controllers.[N].health
    string    Health status.
  storage_controllers.[N].type
    string    Storage controller type.
  storage_controllers.[N].firmware_version
    string    Firmware version.
  storage_controllers.[N].supported_raid_levels.[N]
    array<string>    Supported RAID levels.
  storage_controllers.[N].mode
    string    Storage controller mode.
  storage_controllers.[N].configuration_version
    string    The storage controller configuration version.
  storage_controllers.[N].sas_address
    string    SAS address.
  storage_controllers.[N].capacitance_name
    string    Name of a storage controller (BBU) capacitor.
  storage_controllers.[N].capacitance_state
    string    Enabling status of a storage controller (BBU) capacitor.
  storage_controllers.[N].capacitance_health
    string    Health status of a storage controller (BBU) capacitor.
  storage_controllers.[N].min_stripe_size_bytes
    integer    The minimum stripe size supported by a controller.
  storage_controllers.[N].max_stripe_size_bytes
    integer    The maximum stripe size supported by a controller.
  storage_controllers.[N].volumes.[N].name
    string    Name of a logical disk.
  storage_controllers.[N].volumes.[N].volume_raid_level
    string    RAID level.
  storage_controllers.[N].volumes.[N].capacity_bytes
    integer    Capacity (unit: byte).
  storage_controllers.[N].volumes.[N].optimum_io_size_bytes
    integer    Stripe size of a logical disk (unit: byte).
  storage_controllers.[N].volumes.[N].current_read_policy
    string    Current read policy.
  storage_controllers.[N].volumes.[N].default_read_policy
    string    Default read policy.
  storage_controllers.[N].volumes.[N].current_write_policy
    string    Current write policy.
  storage_controllers.[N].volumes.[N].default_write_policy
    string    Default write policy.
  storage_controllers.[N].volumes.[N].access_policy
    string    Access policy.
  storage_controllers.[N].volumes.[N].current_io_policy
    string    Current I/O policy.
  storage_controllers.[N].volumes.[N].default_io_policy
    string    Current I/O policy.
  storage_controllers.[N].volumes.[N].drives.[N].id
    string    Driver resource ID.
  storage_controllers.[N].volumes.[N].drives.[N].name
    string    Drive resources name.
  storage_controllers.[N].volumes.[N].drives.[N].manufacturer
    string    Manufacturer of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].model
    string    Driver model.
  storage_controllers.[N].volumes.[N].drives.[N].serial_number
    string    Serial number of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].revision
    string    Drive version.
  storage_controllers.[N].volumes.[N].drives.[N].media_type
    string    Media type of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].protocol
    string    Driver-compliant protocol.
  storage_controllers.[N].volumes.[N].drives.[N].sas_address.[N]
    array<string>    SAS address.
  storage_controllers.[N].volumes.[N].drives.[N].capacity_bytes
    integer    Capacity (unit: byte).
  storage_controllers.[N].volumes.[N].drives.[N].capable_speed_gbs
    integer    Maximum rate of the driver interface (unit: Gbit/s).
  storage_controllers.[N].volumes.[N].drives.[N].negotiated_speed_gbs
    integer    Negotiated rate of the driver interface (unit: Gbit/s).
  storage_controllers.[N].volumes.[N].drives.[N].hotspare_type
    string    Hot spare status of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].hours_of_powered_up
    integer    Power-on runtime of a driver (unit: hour).
  storage_controllers.[N].volumes.[N].drives.[N].power_state
    string    Driver power status.
  storage_controllers.[N].volumes.[N].drives.[N].patrol_state
    string    Driver inspection status.
  storage_controllers.[N].volumes.[N].drives.[N].associated_resource
    string    Resource owner of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].predicted_media_life_left_percent
    integer    Remaining lifetime (in percentage) of a driver.
  storage_controllers.[N].volumes.[N].drives.[N].health
    string    Health status.
  storage_controllers.[N].volumes.[N].status.state
    string    Volume state
  storage_controllers.[N].volumes.[N].status.health
    string    Hardware health status.
    OK
    Warning
    Critical
    Unknown
  storage_controllers.[N].drives.[N]
    array<string>    List of managed drives.
  metrics.[N].metric_name
    string    metric name
  metrics.[N].metric_devices.[N]
    array<string>    device name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fans": [
    {
      "model": "02311VSF 8038+",
      "name": "Fan1",
      "part_number": "02311VSF",
      "reading": 0,
      "reading_units": "string",
      "speed_ratio": 0,
      "status": {
        "health": "OK",
        "state": "Enabled"
      }
    }
  ],
  "memorys": [
    {
      "allowed_speed_mhz": 0,
      "bom_number": "string",
      "capacity_mib": 0,
      "data_width_bits": 0,
      "health": "string",
      "manufacturer": "string",
      "memory_device_type": "string",
      "min_voltage_millivolt": 0,
      "name": "string",
      "operating_speed_mhz": 0,
      "part_number": "string",
      "position": "string",
      "rank_count": 0,
      "serial_number": "string",
      "state": "string",
      "technology": "string",
      "type_detail": "string"
    }
  ],
  "metrics": [
    {
      "metric_devices": [
        "cpu1",
        "cpu2"
      ],
      "metric_name": "cpu_health"
    }
  ],
  "network_adapters": [
    {
      "associated_resource": "CPU1",
      "card_manufacturer": "Intel",
      "card_model": "X722",
      "driver_name": null,
      "driver_version": null,
      "firmware_version": null,
      "health": "string",
      "manufacturer": "Huawei",
      "model": "2*10GE+2*GE",
      "name": "LOM",
      "network_ports": [
        {
          "active_link_technology": "Ethernet",
          "associated_network_addresses": "string",
          "auto_neg": "string",
          "bdf": "string",
          "firmware_package_version": "string",
          "link_status": "Up",
          "permanent_mac_address": "string",
          "physical_port_number": "4",
          "port_max_speed": "string",
          "port_type": "string"
        }
      ],
      "pcb_version": ".B",
      "position": "Intel",
      "slot_number": 2
    }
  ],
  "powers": [
    {
      "active_standby": "string",
      "firmware_version": "string",
      "line_input_voltage": 0,
      "manufacturer": "string",
      "model": "string",
      "name": "string",
      "output_voltage": 0,
      "part_number": "string",
      "power_capacity_watts": 0,
      "power_supply_type": "string",
      "protocol": "string",
      "serial_number": "string",
      "slot_number": 0,
      "status": {
        "health": "OK",
        "state": "Enabled"
      }
    }
  ],
  "processors": [
    {
      "frequency_mhz": 0,
      "health": "string",
      "l1_cache_kib": "1152",
      "l2_cache_kib": "18432",
      "l3_cache_kib": "25344",
      "manufacturer": "string",
      "max_speed_mhz": 4000,
      "model": "Intel(R) Xeon(R) Gold 6151 CPU @ 3.00GHz",
      "name": "string",
      "other_parameters": "string",
      "part_number": "string",
      "serial_number": "string",
      "socket": 0,
      "state": "string",
      "temperature": 0,
      "total_cores": 18,
      "total_enabled_cores": 0,
      "total_enabled_threads": 0,
      "total_threads": 36
    }
  ],
  "storage_controllers": [
    {
      "capacitance_health": "OK",
      "capacitance_name": "CVPM02",
      "capacitance_state": "Enabled",
      "configuration_version": "5.1400.00-0007",
      "drives": [
        "string"
      ],
      "firmware_version": "5.140.00-3515",
      "health": "string",
      "manufacturer": "string",
      "max_stripe_size_bytes": 0,
      "min_stripe_size_bytes": 0,
      "mode": "RAID",
      "model": "string",
      "name": "RAIDStorage0",
      "sas_address": "5000c500c1a404fd,0000000000000000",
      "state": "string",
      "supported_raid_levels": [
        "string"
      ],
      "type": "SAS3508",
      "volumes": [
        {
          "access_policy": "ReadWrite",
          "capacity_bytes": 1198999470080,
          "current_io_policy": "string",
          "current_read_policy": "ReadAhead",
          "current_write_policy": "WriteBackWithBBU",
          "default_io_policy": "string",
          "default_read_policy": "ReadAhead",
          "default_write_policy": "WriteBackWithBBU",
          "drives": [
            {
              "associated_resource": "cpu1",
              "capable_speed_gbs": 12,
              "capacity_bytes": 1198999470080,
              "health": "string",
              "hotspare_type": "string",
              "hours_of_powered_up": 34997,
              "id": "string",
              "manufacturer": "SEAGATE",
              "media_type": "HDD",
              "model": "ST1200MM0009",
              "name": "string",
              "negotiated_speed_gbs": 12,
              "patrol_state": "DoneOrNotPatrolled",
              "power_state": "Spun Up",
              "predicted_media_life_left_percent": 0,
              "protocol": "SAS",
              "revision": "N003",
              "sas_address": [
                "5000c500c1a404fd,0000000000000000"
              ],
              "serial_number": "WFK40Z8M"
            }
          ],
          "name": "LogicalDrive0",
          "optimum_io_size_bytes": 262144,
          "status": {
            "health": "OK",
            "state": "Optimal"
          },
          "volume_raid_level": "RAID1"
        }
      ]
    }
  ],
  "summary": {
    "main_board_manufacturer": "string",
    "main_board_serial_number": "string",
    "manufacturer": "string",
    "model": "string",
    "sn": "string"
  }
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

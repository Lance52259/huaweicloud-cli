# ShowServerHardwareAttributes

获取详细硬件信息

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/{{id}}/hardware-attributes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    imetal server id
```

## 请求示例

```bash
hcloud CloudDC ShowServerHardwareAttributes --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  summary.sn
    string    serial number
  summary.manufacturer
    string    制造商
  summary.model
    string    型号
  summary.main_board_manufacturer
    string    主板厂商
  summary.main_board_serial_number
    string    主板序列号
  memorys.[N].name
    string    名称
  memorys.[N].capacity_mib
    integer    表示系统的总内存容量（单位：MiB）
  memorys.[N].manufacturer
    string    制造商
  memorys.[N].memory_device_type
    string    内存类型：DDR4/DDR6
  memorys.[N].allowed_speed_mhz
    integer    主频（单位：MHz）
  memorys.[N].operating_speed_mhz
    integer    当前频率（单位：MHz）
  memorys.[N].serial_number
    string    序列号
  memorys.[N].health
    string    健康状态
  memorys.[N].state
    string    启用状态
  memorys.[N].rank_count
    integer    Rank数量
  memorys.[N].data_width_bits
    integer    数据带宽
  memorys.[N].part_number
    string    部件编号
  memorys.[N].min_voltage_millivolt
    integer    最小电压
  memorys.[N].bom_number
    string    Bom编码
  memorys.[N].type_detail
    string    类型详细信息
  memorys.[N].technology
    string    技术
  memorys.[N].position
    string    位置
  processors.[N].name
    string    处理器名称
  processors.[N].manufacturer
    string    制造商
  processors.[N].model
    string    处理器型号
  processors.[N].total_cores
    integer    处理器的总核数
  processors.[N].total_enabled_cores
    integer    启用的核心数
  processors.[N].total_threads
    integer    处理器的总线程数
  processors.[N].total_enabled_threads
    integer    启用的总线程
  processors.[N].socket
    integer    处理器的插槽号
  processors.[N].max_speed_mhz
    integer    处理器的最大主频（单位：MHz）
  processors.[N].temperature
    integer    处理器的温度
  processors.[N].l1_cache_kib
    integer    一级缓存（单位：KiB）
  processors.[N].l2_cache_kib
    integer    二级缓存（单位：KiB）
  processors.[N].l3_cache_kib
    integer    三级缓存（单位：KiB）
  processors.[N].frequency_mhz
    integer    处理器的主频
  processors.[N].other_parameters
    string    其他参数
  processors.[N].serial_number
    string    序列号
  processors.[N].part_number
    string    指定CPU资源的部件号
  processors.[N].health
    string    健康状态
  processors.[N].state
    string    状态
  network_adapters.[N].name
    string    名称
  network_adapters.[N].card_model
    string    网络适配器的芯片型号
  network_adapters.[N].model
    string    网络适配器的型号
  network_adapters.[N].manufacturer
    string    网络适配器的制造商
  network_adapters.[N].card_manufacturer
    string    网络适配器的芯片制造商
  network_adapters.[N].position
    string    网络适配器的位置
  network_adapters.[N].slot_number
    integer    网络适配器的卡槽号
  network_adapters.[N].pcb_version
    string    网络适配器的PCB版本
  network_adapters.[N].driver_name
    string    网络适配器的驱动名称
  network_adapters.[N].driver_version
    string    网络适配器的驱动版本
  network_adapters.[N].associated_resource
    string    网络适配器的资源归属
  network_adapters.[N].firmware_version
    string    网络适配器的固件版本
  network_adapters.[N].health
    string    健康状态
  network_adapters.[N].network_ports.[N].physical_port_number
    string    网络端口的物理端口号
  network_adapters.[N].network_ports.[N].link_status
    string    网络端口的物理连接状态
  network_adapters.[N].network_ports.[N].associated_network_addresses
    string    网络端口的网络地址
  network_adapters.[N].network_ports.[N].active_link_technology
    string    网络端口的网络协议
  network_adapters.[N].network_ports.[N].port_type
    string    网络端口的网口类型
  network_adapters.[N].network_ports.[N].port_max_speed
    string    网络端口的最大速率
  network_adapters.[N].network_ports.[N].firmware_package_version
    string    网络端口的固件版本
  network_adapters.[N].network_ports.[N].bdf
    string    网络端口的BDF
  network_adapters.[N].network_ports.[N].auto_neg
    string    协议
  network_adapters.[N].network_ports.[N].permanent_mac_address
    string    永久物理地址
  fans.[N].name
    string    名称
  fans.[N].model
    string    型号
  fans.[N].reading
    integer    转速
  fans.[N].reading_units
    string    转速单位
  fans.[N].part_number
    string    固件编码
  fans.[N].speed_ratio
    integer    速率比
  fans.[N].status.state
    string    硬件启用状态：
    Enabled：启用
    Unenabled：未启用
    Unknown：未知
  fans.[N].status.health
    string    硬件健康状态：
    OK：健康
    Warning：警告
    Critical：严重
    Unknown：未知
  powers.[N].name
    string    电源名称
  powers.[N].slot_number
    integer    槽位
  powers.[N].model
    string    型号
  powers.[N].manufacturer
    string    厂商
  powers.[N].power_supply_type
    string    输入模式
  powers.[N].power_capacity_watts
    integer    额定功率
  powers.[N].line_input_voltage
    integer    输入电压
  powers.[N].output_voltage
    integer    输出电压
  powers.[N].protocol
    string    协议
  powers.[N].active_standby
    string    主备模式
  powers.[N].part_number
    string    部件编号
  powers.[N].serial_number
    string    序列号
  powers.[N].firmware_version
    string    固件版本
  powers.[N].status.state
    string    硬件启用状态：
    Enabled：启用
    Unenabled：未启用
    Unknown：未知
  powers.[N].status.health
    string    硬件健康状态：
    OK：健康
    Warning：警告
    Critical：严重
    Unknown：未知
  storage_controllers.[N].name
    string    名称
  storage_controllers.[N].model
    string    型号
  storage_controllers.[N].manufacturer
    string    制造商
  storage_controllers.[N].state
    string    状态
  storage_controllers.[N].health
    string    健康情况
  storage_controllers.[N].type
    string    存储控制器的类型
  storage_controllers.[N].firmware_version
    string    固件版本
  storage_controllers.[N].supported_raid_levels.[N]
    array<string>    支持的raid级别
  storage_controllers.[N].mode
    string    存储控制器的模式
  storage_controllers.[N].configuration_version
    string    储控制器配置版本
  storage_controllers.[N].sas_address
    string    SAS地址
  storage_controllers.[N].capacitance_name
    string    存储控制器BBU名称
  storage_controllers.[N].capacitance_state
    string    存储控制器电容(BBU)使能状态
  storage_controllers.[N].capacitance_health
    string    存储控制器电容(BBU)健康状态
  storage_controllers.[N].min_stripe_size_bytes
    integer    控制器支持最小条带值
  storage_controllers.[N].max_stripe_size_bytes
    integer    控制器支持最大条带值
  storage_controllers.[N].volumes.[N].name
    string    逻辑盘名称
  storage_controllers.[N].volumes.[N].volume_raid_level
    string    RAID级别
  storage_controllers.[N].volumes.[N].capacity_bytes
    integer    容量（单位：byte）
  storage_controllers.[N].volumes.[N].optimum_io_size_bytes
    integer    逻辑盘的条带大小（单位：byte）
  storage_controllers.[N].volumes.[N].current_read_policy
    string    当前的读策略
  storage_controllers.[N].volumes.[N].default_read_policy
    string    默认的读策略
  storage_controllers.[N].volumes.[N].current_write_policy
    string    当前的写策略
  storage_controllers.[N].volumes.[N].default_write_policy
    string    默认的写策略
  storage_controllers.[N].volumes.[N].access_policy
    string    访问策略
  storage_controllers.[N].volumes.[N].current_io_policy
    string    当前IO策略
  storage_controllers.[N].volumes.[N].default_io_policy
    string    当前IO策略
  storage_controllers.[N].volumes.[N].drives.[N].id
    string    驱动器资源的ID
  storage_controllers.[N].volumes.[N].drives.[N].name
    string    驱动器资源的名称
  storage_controllers.[N].volumes.[N].drives.[N].manufacturer
    string    驱动器的制造商
  storage_controllers.[N].volumes.[N].drives.[N].model
    string    驱动器型号
  storage_controllers.[N].volumes.[N].drives.[N].serial_number
    string    驱动器的序列号
  storage_controllers.[N].volumes.[N].drives.[N].revision
    string    驱动器的版本信息
  storage_controllers.[N].volumes.[N].drives.[N].media_type
    string    驱动器的介质类型
  storage_controllers.[N].volumes.[N].drives.[N].protocol
    string    驱动器遵从的协议
  storage_controllers.[N].volumes.[N].drives.[N].sas_address.[N]
    array<string>    SAS地址
  storage_controllers.[N].volumes.[N].drives.[N].capacity_bytes
    integer    容量（单位：byte）
  storage_controllers.[N].volumes.[N].drives.[N].capable_speed_gbs
    integer    驱动器接口的最大速率（单位：Gbps）
  storage_controllers.[N].volumes.[N].drives.[N].negotiated_speed_gbs
    integer    驱动器接口的协商速率（单位：Gbps）
  storage_controllers.[N].volumes.[N].drives.[N].hotspare_type
    string    驱动器的热备状态
  storage_controllers.[N].volumes.[N].drives.[N].hours_of_powered_up
    integer    驱动器上电运行时间（单位：h）
  storage_controllers.[N].volumes.[N].drives.[N].power_state
    string    驱动器电源状态
  storage_controllers.[N].volumes.[N].drives.[N].patrol_state
    string    驱动器巡检状态
  storage_controllers.[N].volumes.[N].drives.[N].associated_resource
    string    驱动器的资源归属
  storage_controllers.[N].volumes.[N].drives.[N].predicted_media_life_left_percent
    integer    驱动器的剩余寿命百分比
  storage_controllers.[N].volumes.[N].drives.[N].health
    string    健康状态
  storage_controllers.[N].volumes.[N].status.state
    string    **参数解释**：
    逻辑卷状态
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  storage_controllers.[N].volumes.[N].status.health
    string    硬件健康状态：
    OK：健康
    Warning：警告
    Critical：严重
    Unknown：未知
  storage_controllers.[N].drives.[N]
    array<string>    管理的驱动器列表信息
  metrics.[N].metric_name
    string    **参数解释**：
    监控指标名
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  metrics.[N].metric_devices.[N]
    array<string>    **参数解释**：
    监控指标对象
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

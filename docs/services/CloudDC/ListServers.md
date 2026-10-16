# ListServers

List imetal servers

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页查询时每页行数。最大值为 1000。
    
    默认值：
    当不设置值或设置的值小于 10 时，默认值为 10。
    当设置的值大于 1000 时，默认值为 1000。
  --manage_state
    optional    string    query    **参数解释**：
    服务器管理状态
    **约束限制**：
    不涉及
    **取值范围**：
    - onboard：上架中，用户下单，完成LLD设计。
    - os-ready: 软调完成 服务器完成软调，即将进行转维。
    - ready：交付完成，完成硬装、网调、服务器初始化、软调及转维验收。
    - in-use：使用中，用户发放裸机。
    - maintain:维护中 服务器故障，进入维修
    - offboarding：下架中。
    
    **默认取值**：
    不涉及
  --marker
    optional    string    query    上一页数据的最后一条记录的id
```

## 请求示例

```bash
hcloud CloudDC ListServers --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].id
    string    UUID（Universally Unique Identifier）是一个 128 位的数字，通常以 32 个十六进制数字的形式表示，分为 5 组，用连字符分隔。具体格式如下：
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    其中：
    
    每个 x 是一个十六进制数字（0-9 或 a-f）。
    5 组的长度分别是：8 位、4 位、4 位、4 位 和 12 位。
    为了匹配这种格式的 UUID，可以使用以下正则表达式：
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
  servers.[N].name
    string    Resource Name Type
  servers.[N].project_id
    string    project id
  servers.[N].domain_id
    string    domain id
  servers.[N].manage_state
    string    **参数解释**：
    服务器管理状态
    **约束限制**：
    不涉及
    **取值范围**
    - onboard：上架中，用户下单，完成LLD设计。
    - os-ready: 软调完成 服务器完成软调，即将进行转维。
    - ready：交付完成，完成硬装、网调、服务器初始化、软调及转维验收。
    - in-use：使用中，用户发放裸机。
    - maintain:维护中 服务器故障，进入维修
    - offboarding：下架中。
    
    ```mermaid
    stateDiagram-v2
    
      [*] --> onboard : 完成LLD设计
      onboard --> ready : 完成网调、服务器初始化、软调及转维验收
      ready --> in_use : 发放裸机实例
      ready --> offboarding : 请求下架  
    
      in_use --> ready : 删除裸机实例
      in_use --> offboarding : 请求下架
      offboarding --> [*] : 完成下架
      state "in-use" as in_use
    ```
    **默认取值**：
    不涉及
  servers.[N].frozen_state
    integer    **参数解释**：
    服务器冻结状态
    **约束限制**：
    不涉及
    **取值范围**
    - 0：未冻结。
    - 1: 公安冻结。
    - 2：违规冻结。
    - 3：违规冻结+公安冻结。
    - 4：欠费冻结。
    - 5：欠费冻结+公安冻结。
    - 6：欠费冻结+违规冻结。
    - 7：欠费冻结+公安冻结+违规冻结。
    ```
    **默认取值**：
    不涉及
  servers.[N].power_state
    string    **参数解释**：
    电源状态
    power_state 会根据不同的操作和事件发生转换，常见的状态转换流程如下：
      - 开机流程：off -> on
      - 关机流程：on -> off
      - 重启流程：on -> off -> on
    
    **约束限制**：
    不涉及
    **取值范围**：
    - on：表示节点的电源已开启，硬件处于通电状态，操作系统正在运行或者可以正常启动。这意味着节点能够执行计算任务，为上层应用提供服务。
    - off：表明节点的电源已关闭，硬件停止供电，所有组件处于非工作状态，无法执行任何计算任务。
    
    **默认取值**：
    不涉及
  servers.[N].operation_state
    string    **约束限制**：
    不涉及
    **取值范围**：
    - power-on-processing: 节点正在开启电源的过程中，此时硬件开始通电，但操作系统可能还未完全启动。
    - power-on-succeed: 开启电源成功。
    - power-on-failed: 开启电源失败。
    - power-off-processing: 节点正在关闭电源的过程中，操作系统会进行一些清理工作，如保存数据、关闭服务等，然后切断硬件的电源供应。
    - power-off-succeed: 关闭电源成功。
    - power-off-failed: 关闭电源失败。
    - reboot-processing: 节点正在进行重启操作，即先关闭电源，然后再重新开启。在这个过程中，节点会经历硬件初始化和操作系统启动等步骤。
    - reboot-succeed: 重启操作成功。
    - reboot-failed: 重启操作失败。
    
    **默认取值**：
    不涉及
  servers.[N].health_state
    string    硬件健康状态：
    OK：健康
    Warning：警告
    Critical：严重
    Unknown：未知
  servers.[N].onboard_time
    string    上架时间
  servers.[N].location.dc
    string    服务器所在的机房名称
  servers.[N].location.rack
    string    服务器所在的iRack名称
  servers.[N].location.unit
    string    服务器所在的U位
  servers.[N].hardware_attributes.sn
    string    serial number
  servers.[N].hardware_attributes.manufacturer
    string    制造商
  servers.[N].hardware_attributes.model
    string    型号
  servers.[N].hardware_attributes.main_board_manufacturer
    string    主板厂商
  servers.[N].hardware_attributes.main_board_serial_number
    string    主板序列号
  servers.[N].tags.[N].key
    string    键。最大长度128个字符。
    key需要满足3.1 KEY字符集规范。
  servers.[N].tags.[N].value
    string    值,每个值最大长度255个字符。
  servers.[N].error.error_code
    string    错误码
  servers.[N].error.error_msg
    string    错误描述
  servers.[N].error.error_type
    string    错误类型
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
  page_info.current_count
    integer    本页返回条目数量
  count
    integer    物理服务器总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "page_info": {
    "current_count": 1,
    "next_marker": "01939592-e8fe-7d9b-9332-d58948637755",
    "previous_marker": "01939592-e8fe-7d9b-9332-4589486377a4"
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

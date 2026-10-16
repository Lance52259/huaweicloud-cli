# UpdateExtendAttribute

虚拟接口有bfd与nqa两种可靠性检测方式，您可以通过调用此接口修改可靠性检测的参数，例如检测报文最小发送间隔、检测报文最大发送间隔、检测周期等信息。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/virtual-interfaces/{{virtual_interface_id}}/extend-attributes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virtual_interface_id
    required    string    path    虚拟接口ID。
  --extend_attribute.detect_multiplier
    optional    integer    body    检测的重试次数
  --extend_attribute.ha_mode
    optional    string    body    虚拟接口可用性检测的配置模式。取值范围：
    - auto_single：自动单跳bfd
    - auto_multi：自动多跳bfd
    - static_single：静态单跳bfd
    - static_multi：静态多跳bfd
    - enhance_nqa：增强型nqa
  --extend_attribute.ha_type
    optional    string    body    虚拟接口的可用性检测类型。取值范围：
    - nqa：网络质量分析
    - bfd：双向转发检测
  --extend_attribute.ipv6_local_disclaim
    optional    integer    body    检测的本端的标识，用于静态ipv6 BFD
  --extend_attribute.ipv6_remote_disclaim
    optional    integer    body    检测的远端的标识，用于静态ipv6 BFD
  --extend_attribute.local_disclaim
    optional    integer    body    检测的本端的标识，用于静态BFD
  --extend_attribute.min_rx_interval
    optional    integer    body    检测的接收时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  --extend_attribute.min_tx_interval
    optional    integer    body    检测的发送时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  --extend_attribute.remote_disclaim
    optional    integer    body    检测的远端的标识，用于静态BFD
```

## 请求示例

1. 执行 `hcloud DC UpdateExtendAttribute --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateExtendAttribute --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extend_attribute": {
      "detect_multiplier": 1,
      "ha_mode": "value",
      "ha_type": "value",
      "ipv6_local_disclaim": 1,
      "ipv6_remote_disclaim": 1,
      "local_disclaim": 1,
      "min_rx_interval": 1,
      "min_tx_interval": 1,
      "remote_disclaim": 1
    }
  },
  "path": {
    "project_id": "value",
    "virtual_interface_id": "value"
  }
}
```

```bash
hcloud DC UpdateExtendAttribute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  extend_attribute
    string    -
  extend_attribute.detect_multiplier
    integer    检测的重试次数
  extend_attribute.ha_mode
    string    虚拟接口可用性检测的配置模式。取值范围：
    - auto_single：自动单跳bfd
    - auto_multi：自动多跳bfd
    - static_single：静态单跳bfd
    - static_multi：静态多跳bfd
    - enhance_nqa：增强型nqa
  extend_attribute.ha_type
    string    虚拟接口的可用性检测类型。取值范围：
    - nqa：网络质量分析
    - bfd：双向转发检测
  extend_attribute.ipv6_local_disclaim
    integer    检测的本端的标识，用于静态ipv6 BFD
  extend_attribute.ipv6_remote_disclaim
    integer    检测的远端的标识，用于静态ipv6 BFD
  extend_attribute.local_disclaim
    integer    检测的本端的标识，用于静态BFD
  extend_attribute.min_rx_interval
    integer    检测的接收时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  extend_attribute.min_tx_interval
    integer    检测的发送时长间隔，单位为毫秒。
      - 当ha_type为nqa时，实际生效的时间间隔为按秒为单位将输入的数值向上取整，例如输入1500毫秒，实际时间间隔为2秒；
      - 当ha_type为bfd时，实际生效的时间间隔为按毫秒为单位的输入数值。最小值为200毫秒，最大值为1000毫秒。
  extend_attribute.remote_disclaim
    integer    检测的远端的标识，用于静态BFD
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "extend_attribute": {
    "detect_multiplier": 5,
    "ha_mode": "auto_single",
    "ha_type": "nqa",
    "ipv6_local_disclaim": 500,
    "ipv6_remote_disclaim": 500,
    "local_disclaim": 500,
    "min_rx_interval": 1000,
    "min_tx_interval": 1000,
    "remote_disclaim": 500
  },
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

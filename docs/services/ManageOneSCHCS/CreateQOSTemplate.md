# CreateQOSTemplate

创建QoS规格。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/qostemplates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --accept_average_bandwidth
    required    integer    body    接收平均带宽。参数范围：1-10000。单位：Mbit/s。
  --accept_burst_size
    required    integer    body    接收突发大小。参数范围：1-10000。单位：Mbit/s。
  --accept_max_bandwidth
    required    integer    body    接收峰值带宽。参数范围：accept_average_bandwidth参数值-10000。单位：Mbit/s。
  --name
    required    string    body    QoS规格名称。
  --priority
    required    integer    body    发送优先级。参数范围：7（低），5（中），2（高） 默认：5。
  --send_average_bandwidth
    required    integer    body    发送平均带宽。参数范围：1-10000。单位：Mbit/s。
  --send_burst_size
    required    integer    body    发送突发大小。参数范围：1-10000。单位：Mbit/s。
  --send_max_bandwidth
    required    integer    body    发送峰值带宽。参数范围：send_average_bandwidth参数值-10000。单位：Mbit/s。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateQOSTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "accept_average_bandwidth": 1,
    "accept_burst_size": 1,
    "accept_max_bandwidth": 1,
    "name": "value",
    "priority": 1,
    "send_average_bandwidth": 1,
    "send_burst_size": 1,
    "send_max_bandwidth": 1
  }
}
```

```bash
hcloud ManageOneSCHCS CreateQOSTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "qos_template_id": "2"
}
```

## 常见错误码

该云服务暂无内置错误码数据。

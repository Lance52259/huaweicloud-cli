# ExportLogs

导出防火墙日志

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/logs/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --end_time
    required    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --log_type
    required    string    body    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --start_time
    required    integer    body    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    attack为攻击日志、acl 访问控制日志，flow 流量日志，url url日志
    **默认取值**：
    不涉及
  --filters.[N].field
    optional    string    body    **参数解释**：
    日志字段，如src_ip
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --filters.[N].operator
    optional    string    body    **参数解释**：
    操作符
    **约束限制**：
    不涉及
    **取值范围**：
    equal 等于
    not_equal 不等于
    contain 包含
    starts_with 以开始
    **默认取值**：
    不涉及
  --filters.[N].values.[N]
    optional    array<string>    body    **参数解释**：
    值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --time_zone
    optional    string    body    **参数解释**：
    时区
    **约束限制**：
    不涉及
    **取值范围**：
    "GMT+08:00"
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ExportLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ExportLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1742442512000,
    "filters": [
      {
        "field": "protocol",
        "operator": "equals",
        "values": [
          {}
        ]
      }
    ],
    "log_type": "internet",
    "start_time": 1742442512000,
    "time_zone": "string",
    "type": "attack"
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ExportLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

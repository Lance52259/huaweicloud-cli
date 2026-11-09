# ShowHtapErrorLogDetail

获取内核错误日志信息

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/starrocks/error-logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    HTAP标准版实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in17，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --end_time
    required    string    body    **参数解释**：
    日志结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    不涉及。
  --level
    required    string    body    **参数解释**：
    日志级别。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **取值范围**：
    不涉及。
  --limit
    required    string    body    **参数解释**：
    查询记录数。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    0-100。
    
    **默认取值**：
    不涉及。
  --node_id
    required    string    body    **参数解释**：
    HTAP标准版实例节点ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    不涉及。
  --start_time
    required    string    body    **参数解释**：
    日志开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **取值范围**：
    不涉及。
  --line_num
    optional    string    body    **参数解释**：
    日志单行序列号，第一次查询时不需要此参数，后续分页查询时需要使用，可从上次查询的返回信息中获取。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowHtapErrorLogDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowHtapErrorLogDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "2025-05-12T02:14:27+0100",
    "level": "WARNING",
    "limit": 10,
    "line_num": 1669344916000,
    "node_id": "aeb9e81135b34197bab8636fc8a1c569no17",
    "start_time": "2025-05-12T00:14:27+0100"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowHtapErrorLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_log_list.[N].node_id
    string    **参数解释**：
    HTAP标准版实例节点ID。
    
    **取值范围**：
    
    不涉及。
  error_log_list.[N].time
    string    **参数解释**：
    日志时间。
    
    **取值范围**：
    
    不涉及。
  error_log_list.[N].level
    string    **参数解释**：
    日志级别。
    
    **取值范围**：
    
    不涉及。
  error_log_list.[N].content
    string    **参数解释**：
    日志内容。
    
    **取值范围**：
    
    不涉及。
  error_log_list.[N].line_num
    string    **参数解释**：
    日志单行序列号，第一次查询时不需要此参数，后续分页查询时需要使用，可从上次查询的返回信息中获取。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_log_list": [
    {
      "content": "[MY-012091] [InnoDB] Allocated tablespace ID 6 for mysql/node_host_status, old maximum was 4",
      "level": "WARNING",
      "line_num": "1669344916000",
      "node_id": "941d21130b3c4899ad1a752a0945befdno07",
      "time": "2025-04-24T03:25:19"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

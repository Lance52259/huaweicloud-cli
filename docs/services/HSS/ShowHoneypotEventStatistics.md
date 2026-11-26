# ShowHoneypotEventStatistics

查询蜜罐事件统计

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/honeypot/event/statistics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --begin_time
    optional    integer    query    开始时间，13位时间戳
  --end_time
    optional    integer    query    结束时间，13位时间戳
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --last_days
    optional    integer    query    查询时间范围天数，与自定义查询时间begin_time，end_time互斥
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowHoneypotEventStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowHoneypotEventStatistics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "begin_time": 1,
    "end_time": 1,
    "enterprise_project_id": "value",
    "last_days": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowHoneypotEventStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  risky_host_num
    integer    **参数解释**：
    存在风险的服务器数量
    **取值范围**：
    最小值0，最大值2147483647
  protection_host_num
    integer    **参数解释**：
    防护服务器数量
    **取值范围**：
    最小值0，最大值2147483647
  critical_risky_num
    integer    **参数解释**：
    致命风险数量
    **取值范围**：
    最小值0，最大值2147483647
  high_risky_num
    integer    **参数解释**：
    高危风险数量
    **取值范围**：
    最小值0，最大值2147483647
  medium_risky_num
    integer    **参数解释**：
    中危风险数量
    **取值范围**：
    最小值0，最大值2147483647
  low_risky_num
    integer    **参数解释**：
    低危风险数量
    **取值范围**：
    最小值0，最大值2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "critical_risky_num": 1,
  "high_risky_num": 1,
  "low_risky_num": 1,
  "medium_risky_num": 1,
  "protection_host_num": 1,
  "risky_host_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

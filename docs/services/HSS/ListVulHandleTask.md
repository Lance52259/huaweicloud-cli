# ListVulHandleTask

查询漏洞处置任务列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/handle/tasks`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --handle_type
    optional    string    query    **参数解释**:
    处置任务类型
    **约束限制**:
    不涉及
    **取值范围**:
    - immediate_repair：立即修复。
    - verify：验证。
    
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --max_start_time
    optional    integer    query    **参数解释**:
    任务开始时间的最大值，时间戳，单位毫秒
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --min_start_time
    optional    integer    query    **参数解释**:
    任务开始时间的最小值，时间戳，单位毫秒
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --status
    optional    string    query    **参数解释**:
    任务状态
    **约束限制**:
    不涉及
    **取值范围**:
    - running：执行中。
    - finished：已完成。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListVulHandleTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHandleTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "handle_type": "value",
    "limit": 1,
    "max_start_time": 1,
    "min_start_time": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListVulHandleTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    记录总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].id
    string    **参数解释**:
    任务ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].handle_type
    string    **参数解释**:
    处置任务类型
    **取值范围**:
    - immediate_repair：立即修复。
    - verify：验证。
  data_list.[N].status
    string    **参数解释**:
    任务状态
    **取值范围**:
    - running：执行中。
    - finished：已完成。
  data_list.[N].start_time
    integer    **参数解释**:
    任务开始时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].end_time
    integer    **参数解释**:
    任务结束时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].vul_types.[N]
    array<string>    **参数解释**:
    任务涉及的漏洞类型列表
    **取值范围**:
    最小值0，最大值100
  data_list.[N].ready_num
    integer    **参数解释**:
    等待执行的数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].running_num
    integer    **参数解释**:
    执行中的数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].success_num
    integer    **参数解释**:
    执行成功的数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].failed_num
    integer    **参数解释**:
    执行失败的数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].estimated_time
    number    **参数解释**:
    预计还需要多长时间
    **取值范围**:
    最小值0，最大值604800
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "end_time": 1743523207894,
      "estimated_time": 8.5,
      "failed_num": 0,
      "handle_type": "immediate_repair",
      "id": "eab583a8-ff16-4b7a-aefc-e95ad3a78388",
      "ready_num": 0,
      "running_num": 1,
      "start_time": 1743523207894,
      "status": "running",
      "success_num": 0,
      "vul_types": [
        "linux_vul"
      ]
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

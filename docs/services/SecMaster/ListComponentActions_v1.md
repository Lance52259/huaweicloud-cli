# ListComponentActions

查询插件的函数、连接器和管理器列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/components/{{component_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --component_id
    required    string    path    插件id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --enabled
    required    boolean    query    是否启用
  --limit
    optional    integer    query    **参数解释：**
    数据量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud SecMaster ListComponentActions/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListComponentActions/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "enabled": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SecMaster ListComponentActions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    响应的返回码
    **约束限制**:
    不涉及
  total
    integer    **参数解释**:
    数据总条数
    **约束限制**:
    不涉及
  size
    integer    **参数解释**:
    当前页大小
    **约束限制**:
    不涉及
  page
    integer    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  message
    string    **参数解释**:
    响应的错误信息
    **约束限制**:
    不涉及
  success
    boolean    **参数解释**:
    是否响应成功
    **约束限制**:
    不涉及
  request_id
    string    **参数解释**:
    请求id
    **约束限制**:
    不涉及
  data.[N].id
    string    插件执行函数id
  data.[N].action_name
    string    插件执行函数名称
  data.[N].action_desc
    string    插件执行函数描述
  data.[N].action_type
    string    执行函数类型，可选action/connector/manager
  data.[N].create_time
    string    创建时间
  data.[N].creator_name
    string    创建者名称
  data.[N].can_update
    boolean    是否可升级，true/false
  data.[N].action_version_id
    string    当前启用的插件执行函数版本id
  data.[N].action_version_name
    string    当前启用的用户自定义执行函数版本别名
  data.[N].action_version_number
    string    当前启用的执行函数版本号
  data.[N].action_enable
    string    启用/禁用状态
  data.[N].action_input
    string    当前启用的执行函数版本输入参数列表
  data.[N].action_output
    string    当前启用的执行函数版本输出参数列表
  data.[N].action_versions.[N].id
    string    插件执行函数版本id
  data.[N].action_versions.[N].create_time
    string    创建时间
  data.[N].action_versions.[N].creator_name
    string    创建者名称
  data.[N].action_versions.[N].update_time
    string    更新时间
  data.[N].action_versions.[N].action_version_name
    string    用户自定义执行函数版本别名
  data.[N].action_versions.[N].action_version_number
    string    内部生成的执行函数版本号，只会递增
  data.[N].action_versions.[N].action_version_desc
    string    版本描述
  data.[N].action_versions.[N].action_input
    string    执行函数版本输入参数列表
  data.[N].action_versions.[N].action_output
    string    执行函数版本输出参数列表
  data.[N].action_versions.[N].action_code
    string    执行函数代码
  data.[N].action_versions.[N].action_status
    string    版本审核状态
  data.[N].action_versions.[N].action_enable
    string    启用/禁用状态
  data.[N].action_versions.[N].debug_result
    string    调试结果
  data.[N].action_versions.[N].debug_output
    string    调试输出
  data.[N].action_versions.[N].debug_log
    string    调试日志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "action_desc": "demo_description",
      "action_enable": "enabled",
      "action_input": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \"\",\"required\": false,\"readonly\": false}]",
      "action_name": "listHostRoute",
      "action_output": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \"\",\"required\": false,\"readonly\": false}]",
      "action_type": "action",
      "action_version_id": "c6f3c459-04d6-4d28-bef3-755f62b3f2af",
      "action_version_name": "v1",
      "action_version_number": "v1",
      "action_versions": [
        {
          "action_code": "demo_code",
          "action_enable": "enabled",
          "action_input": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \"\",\"required\": false,\"readonly\": false}]",
          "action_output": "[{\"name\": \"language\",\"key\": \"language\",\"description\": \"language\",\"default_value\": \"\",\"type\": \"String\",\"extra\": \"\",\"required\": false,\"readonly\": false}]",
          "action_status": "approved",
          "action_version_desc": "this is v1",
          "action_version_name": "v1",
          "action_version_number": "v1",
          "create_time": "2024-06-19T19:29:02.000Z+0800",
          "creator_name": "system",
          "debug_log": "Run success",
          "debug_output": "The output is 192.168.1.1",
          "debug_result": "success",
          "id": "c6f3c459-04d6-4d28-bef3-755f62b3f2af",
          "update_time": "2024-06-19T19:29:02.000Z+0800"
        }
      ],
      "can_update": false,
      "create_time": "2024-06-19T19:29:02.000Z+0800",
      "creator_name": "system",
      "id": "ffe64aa4-6cab-4fc0-9cf0-bb2368a64b48"
    }
  ],
  "message": "message",
  "page": 1,
  "request_id": "xxxxxx",
  "size": 1,
  "success": true,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

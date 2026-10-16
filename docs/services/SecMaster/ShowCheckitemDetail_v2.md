# ShowCheckitemDetail

查询检查项详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/{{checkitem_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，参考值：zh-cn、en-us
    **约束限制：**
    不涉及
    **取值范围：**
    zh-cn：中文环境
    en-us：英文环境
    **默认取值：**
    不涉及
  --checkitem_id
    required    string    path    检查项uuid
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ShowCheckitemDetail/v2 --cli-profile=profileName --project_id=value --X-Language=value --checkitem_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  uuid
    string    检查项的id
  aggregation_handle_status
    string    检查项结果聚合状态
  audit_procedure
    string    检查项的检查过程
  impact
    string    检查项的影响
  cloud_server
    string    检查项所属云服务
  description
    string    对检查项的描述
  level
    string    表示该检查项的严重程度
    informational：提示
    low: 低危
    medium：中危
    high: 高危
    fatal：致命
  method
    integer    表示该检查项的检查方式
    0：手动
    1：自动
    3: 自动-剧本流程
    4: 自动-企业主机安全
    5：自动-配置审计服务
  name
    string    检查项的名称
  source
    integer    表示该检查项的来源
    0：自动
    2: 自动-剧本流程
    3: 手动
    4: 自动-企业主机安全
    5：自动-配置审计服务
  workflow_id
    string    **参数解释**:
    流程ID
    **约束限制**:
    不涉及
  spec_checkitem_list.[N].checkitem_uuid
    string    检查项的uuid
  spec_checkitem_list.[N].create_time
    string    遵从包创建时间戳
  spec_checkitem_list.[N].language
    string    遵从包创建的语言环境
  spec_checkitem_list.[N].name
    string    遵从包名称
  spec_checkitem_list.[N].remove_time
    string    遵从包删除时间戳
  spec_checkitem_list.[N].specification_uuid
    string    遵从包的uuid
  spec_checkitem_list.[N].uuid
    string    uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregation_handle_status": "string",
  "audit_procedure": "string",
  "cloud_server": "cloudservices",
  "description": "test search",
  "impact": "string",
  "level": "medium",
  "method": 0,
  "name": "test checkitem",
  "source": 2,
  "spec_checkitem_list": [
    {
      "checkitem_uuid": "string",
      "create_time": "string",
      "language": "string",
      "name": "string",
      "remove_time": "string",
      "specification_uuid": "string",
      "uuid": "string"
    }
  ],
  "uuid": "string",
  "workflow_id": "stringstringstringstringstringst"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

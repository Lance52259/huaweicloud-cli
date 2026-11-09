# SearchCheckitems

查询检查项列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --catalog_uuid
    optional    string    body    检查项所属的目录id
  --compliance_package_id
    optional    string    body    检查项所属的遵从包id
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --limit
    optional    integer    body    分页大小
  --name
    optional    string    body    按照检查项名称进行筛选
  --offset
    optional    integer    body    偏移量，表示查询该偏移量后面的记录
  --order
    optional    string    body    降序或升序
    DESC：降序
    ASC: 升序
  --query_mode
    optional    string    body    按照什么维度进行筛选
  --severity
    optional    string    body    按照检查项严重等级进行筛选
    Fatal：致命
    High：高危
    Medium：中危
    Low：低危
    Tips：提示
  --sort_by
    optional    string    body    排序关键字
  --source_list.[N]
    optional    array<integer>    body    按照检查项对的执行方式进行筛选。0：kotlin; 2：剧本流程；3：手动；4：主机接入
  --suggestion
    optional    string    body    按照检查项建议进行筛选
  --type
    optional    integer    body    表示该检查项的类型
    0：内
    1: 自定义
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster SearchCheckitems/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster SearchCheckitems/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "catalog_uuid": "909494e3-558e-46b6-a9eb-07a8e18ca621",
    "compliance_package_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "limit": 10,
    "name": "启用透明数据加密",
    "offset": 0,
    "order": "DESC",
    "query_mode": "CheckResult",
    "severity": "High",
    "sort_by": "last_observed_time",
    "source_list": [
      {}
    ],
    "suggestion": "SQLServer实例部署在不同的可用区，可提高容灾能力。",
    "type": 0
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster SearchCheckitems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  builtin_checkitem_num
    number    内置检查项个数
  checkitem_num
    number    检查项总数
  customized_checkitem_num
    number    自定义检查项个数
  count
    number    检查项总数
  checkitems.[N].uuid
    string    检查项的id
  checkitems.[N].aggregation_handle_status
    string    检查项结果聚合状态
  checkitems.[N].audit_procedure
    string    检查项的检查过程
  checkitems.[N].impact
    string    检查项的影响
  checkitems.[N].cloud_server
    string    检查项所属云服务
  checkitems.[N].description
    string    对检查项的描述
  checkitems.[N].level
    string    表示该检查项的严重程度
    informational：提示
    low: 低危
    medium：中危
    high: 高危
    fatal：致命
  checkitems.[N].method
    integer    表示该检查项的检查方式
    0：手动
    1：自动
    3: 自动-剧本流程
    4: 自动-企业主机安全
    5：自动-配置审计服务
  checkitems.[N].name
    string    检查项的名称
  checkitems.[N].source
    integer    表示该检查项的来源
    0：自动
    2: 自动-剧本流程
    3: 手动
    4: 自动-企业主机安全
    5：自动-配置审计服务
  checkitems.[N].workflow_id
    string    **参数解释**:
    流程ID
    **约束限制**:
    不涉及
  checkitems.[N].spec_checkitem_list.[N].checkitem_uuid
    string    检查项的uuid
  checkitems.[N].spec_checkitem_list.[N].create_time
    string    遵从包创建时间戳
  checkitems.[N].spec_checkitem_list.[N].language
    string    遵从包创建的语言环境
  checkitems.[N].spec_checkitem_list.[N].name
    string    遵从包名称
  checkitems.[N].spec_checkitem_list.[N].remove_time
    string    遵从包删除时间戳
  checkitems.[N].spec_checkitem_list.[N].specification_uuid
    string    遵从包的uuid
  checkitems.[N].spec_checkitem_list.[N].uuid
    string    uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "builtin_checkitem_num": 10,
  "checkitem_num": 10,
  "checkitems": [
    {
      "aggregation_handle_status": "string",
      "audit_procedure": "string",
      "cloud_server": "cloudservices",
      "description": "test checkitem",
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
  ],
  "count": 10,
  "customized_checkitem_num": 10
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

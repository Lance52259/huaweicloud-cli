# ShowPreProcessRulesList

查询预处理规则列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/preprocess-rules/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释**:
    工作空间ID
    **取值范围**:
    不涉及
  --limit
    required    integer    body    **参数解释**:
    当前页码
    **约束限制**:
    不涉及
  --mapping_id
    required    string    body    映射id
  --offset
    required    integer    body    **参数解释：**
    偏移量
    **约束限制：**
    0-10000
    **取值范围：**
    不涉及
    **默认取值：**
    0
  --end_time
    optional    string    body    创建结束时间
  --mapper_ids.[N]
    optional    array<string>    body    映射id
  --name
    optional    string    body    名称
  --start_time
    optional    string    body    创建开始时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ShowPreProcessRulesList/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ShowPreProcessRulesList/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "string",
    "limit": 0,
    "mapper_ids": [
      {}
    ],
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "name": "暴力破解预处理",
    "offset": 0,
    "start_time": "string"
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
hcloud SecMaster ShowPreProcessRulesList/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    **参数解释**:
    错误码
    **取值范围**:
    不涉及
  message
    string    **参数解释**:
    错误描述
    **取值范围**:
    不涉及
  size
    integer    分页查询数据大小
  page
    integer    当前页码
  total
    integer    总数
  data.[N].id
    string    映射id
  data.[N].name
    string    名称
  data.[N].project_id
    string    映射id
  data.[N].workspace_id
    string    映射id
  data.[N].mapping_id
    string    映射id
  data.[N].mapper_id
    string    映射id
  data.[N].mapper_type_id
    string    映射id
  data.[N].action
    string    预处理选项: drop-丢弃
  data.[N].creator_id
    string    创建者id
  data.[N].creator_name
    string    创建者名称
  data.[N].expression
    string    表达式
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    更新时间
  data.[N].modifier_id
    string    修改者id
  data.[N].modifier_name
    string    修改者名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "action": "drop",
      "create_time": "2026-01-17T15:28:41.000Z+0800",
      "creator_id": "b40b54b1f27a4224aa0c95ede5b5a46a",
      "creator_name": "test_creator",
      "expression": "",
      "id": "1c7d66d9-df5b-4113-89f5-2ca74362be54",
      "mapper_id": "03689b2c-cba5-3665-9805-fe675b66d90f",
      "mapper_type_id": "aa123ba5c76e48e9e7161ddc238d2351",
      "mapping_id": "b8ab9440-9603-4ee2-87ef-056c51dc2abf",
      "modifier_id": "",
      "modifier_name": "",
      "name": "Global ICMP Abnormal",
      "project_id": "15645222e8744afa985c93dab6341da6",
      "update_time": "2026-01-17T15:28:41.000Z+0800",
      "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
    }
  ],
  "message": "",
  "page": 0,
  "size": 1000,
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

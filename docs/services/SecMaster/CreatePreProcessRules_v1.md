# CreatePreProcessRules

创建预处理规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/preprocess-rules`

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
  --mapping_id
    required    string    body    映射id
  --preprocess_rules.[N].action
    optional    string    body    预处理选项: drop-丢弃
  --preprocess_rules.[N].expression
    optional    string    body    表达式
  --preprocess_rules.[N].mapper_id
    optional    string    body    映射id
  --preprocess_rules.[N].mapper_type_id
    optional    string    body    映射id
  --preprocess_rules.[N].name
    optional    string    body    名称
  --project_id
    optional    string    body    映射id
  --workspace_id
    optional    string    body    映射id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreatePreProcessRules/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreatePreProcessRules/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "mapping_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "preprocess_rules": [
      {
        "action": "drop",
        "expression": "{\"filter\":{\"conditions\":[{\"name\":\"c1\",\"data\":[\"title\",\"==\",\"xxxx\"],\"is_context\":false}],\"logics\":[\"title\"]}}",
        "mapper_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "mapper_type_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
        "name": "test_create"
      }
    ],
    "project_id": "38173e29-ba56-404e-84d7-71ca33d0e416",
    "workspace_id": "38173e29-ba56-404e-84d7-71ca33d0e416"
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
hcloud SecMaster CreatePreProcessRules/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  data.project_id
    string    映射id
  data.workspace_id
    string    映射id
  data.mapping_id
    string    映射id
  data.preprocess_rules.[N].id
    string    映射id
  data.preprocess_rules.[N].name
    string    名称
  data.preprocess_rules.[N].mapper_id
    string    映射id
  data.preprocess_rules.[N].mapper_type_id
    string    映射id
  data.preprocess_rules.[N].action
    string    预处理选项: drop-丢弃
  data.preprocess_rules.[N].expression
    string    表达式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "mapping_id": "b8ab9440-9603-4ee2-87ef-056c51dc2abf",
    "preprocess_rules": [
      {
        "action": "drop",
        "expression": "",
        "id": "1c7d66d9-df5b-4113-89f5-2ca74362be54",
        "mapper_id": "03689b2c-cba5-3665-9805-fe675b66d90f",
        "mapper_type_id": "aa123ba5c76e48e9e7161ddc238d2351",
        "name": "Global ICMP Abnormal"
      }
    ],
    "project_id": "15645222e8744afa985c93dab6341da6",
    "workspace_id": "57b5073d-9026-423f-96c3-2f427e5c008f"
  },
  "message": ""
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

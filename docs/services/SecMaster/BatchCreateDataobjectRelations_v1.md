# BatchCreateDataobjectRelations

批量关联数据对象

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/{{dataclass_type}}/{{related_dataclass_type}}/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dataclass_type
    required    string    path    关联主体数据对象所属数据类，小写复数，如告警为alerts，事件为incidents
  --related_dataclass_type
    required    string    path    被关联的数据对象所属数据类，小写复数，如告警为alerts，事件为incidents
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --dataobject_ids.[N]
    optional    array<string>    body    唯一UUID
  --related_dataobject_ids.[N]
    optional    array<string>    body    被关联数据对象的ID列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster BatchCreateDataobjectRelations/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster BatchCreateDataobjectRelations/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataobject_ids": [
      {}
    ],
    "related_dataobject_ids": [
      {}
    ]
  },
  "path": {
    "dataclass_type": "value",
    "project_id": "value",
    "related_dataclass_type": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster BatchCreateDataobjectRelations/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  request_id
    string    请求ID
  success
    boolean    是否成功
  data.error_ids.[N]
    array<string>    唯一UUID
  data.success_ids.[N]
    array<string>    唯一UUID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": {
    "error_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca622"
    ],
    "success_ids": [
      "909494e3-558e-46b6-a9eb-07a8e18ca621"
    ]
  },
  "message": "message",
  "request_id": "xxx",
  "success": false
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

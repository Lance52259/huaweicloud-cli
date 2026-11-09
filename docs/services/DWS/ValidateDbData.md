# ValidateDbData

传入schema或table列表数据，返回存在的数据列表

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/clusters/{{cluster_id}}/{{database}}/validate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    cluster_id
  --database
    required    string    path    database
  --data.[N]
    required    array<string>    body    schema或者table列表。
  --type
    required    string    body    **参数解释**：
    类型。
    **取值范围**：
    - schema
    - table
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWS ValidateDbData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ValidateDbData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data": [
      {}
    ],
    "type": "string"
  },
  "path": {
    "cluster_id": "value",
    "database": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWS ValidateDbData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：
    校验总结果数。
    **默认取值**：
    不涉及。
  success
    integer    **参数解释**：
    校验成功结果数。
    **默认取值**：
    不涉及。
  failure
    integer    **参数解释**：
    校验失败结果数。
    **默认取值**：
    不涉及。
  type
    string    **参数解释**：
    校验数据类型。
    **默认取值**：
    schema、table
  data.[N]
    array<string>    **参数解释**：
    校验成功结果数据。
    **默认取值**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "public",
    "pk"
  ],
  "failure": 1,
  "success": 2,
  "total": 3,
  "type": "schema"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

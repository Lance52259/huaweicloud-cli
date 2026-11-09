# UpdateApplicationGroup

修改分组。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`PUT /v1/groups/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    分组ID。
  --name
    required    string    body    分组名称。
  --sync_mode
    required    string    body    资源关联方式，MANUAL表示手动，AUTO表示智能。
  --relation_configurations.[N].parameters.{*}
    optional    string    body    配置参数。
  --relation_configurations.[N].type
    optional    string    body    配置类型。
  --sync_rules.[N].ep_id
    optional    string    body    企业项目id。
  --sync_rules.[N].rule_tags
    optional    string    body    关联标签。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC UpdateApplicationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC UpdateApplicationGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "name",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "string"
      }
    ],
    "sync_mode": "string",
    "sync_rules": [
      {
        "ep_id": "string",
        "rule_tags": "string"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC UpdateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    分组id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "68511cc08ddf0b61cf6f5b36"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

# BatchCreateOrDeleteTags

批量创建或删除标签。

- 云服务：SCM（SCM）
- 接口版本：v3
- 请求方式：`POST /v3/scm/{{resource_id}}/tags/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    path    证书id。
  --action
    required    string    body    标签操作标识。
    - create：创建。
    - delete：删除。
  --tags.[N].key
    optional    string    body    标签键。
  --tags.[N].value
    optional    string    body    标签值。
```

## 请求示例

1. 执行 `hcloud SCM BatchCreateOrDeleteTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SCM BatchCreateOrDeleteTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_id": "value"
  }
}
```

```bash
hcloud SCM BatchCreateOrDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desc
    string    请求结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desc": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

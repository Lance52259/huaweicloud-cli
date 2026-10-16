# UpdateDeviceCertificate

该接口用于更新GB/T28181用户名密码凭证。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/credentials/codes/{{username}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --username
    required    string    path    凭证用户名
  --description
    optional    string    body    凭证描述，最大字符串长度为500。
  --new_password
    optional    string    body    设置的新密码。长度为8位～32位的字符串，至少包含以下两种字符：大写字母、小写字母、数字和特殊字符（@#_-*）。不能与凭证用户名或与其倒序相同，且不能与原密码相同。
  --password
    optional    string    body    凭证密码，如果要修改密码，则必须带有原密码。
```

## 请求示例

1. 执行 `hcloud VIS UpdateDeviceCertificate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateDeviceCertificate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "new_password": "value",
    "password": "value"
  },
  "path": {
    "project_id": "value",
    "username": "value"
  }
}
```

```bash
hcloud VIS UpdateDeviceCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "VIS.0102",
  "error_msg": "The username of GB28181 password is not found."
}
```

## 常见错误码

该云服务暂无内置错误码数据。

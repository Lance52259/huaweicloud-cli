# UpdateAksk

该接口用于更新AK/SK凭证，AK/SK用于RTMP推流的鉴权

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/credentials/aksks/{{access_key}}`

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
  --access_key
    required    string    path    凭证AK
  --description
    optional    string    body    凭证描述，不填为空。可填字符串最大长度为500。
  --name
    optional    string    body    凭证名称。长度为1位到32位之间，可以包含字母、数字、中划线或者下划线，不能包含其他的特殊字符。
```

## 请求示例

1. 执行 `hcloud VIS UpdateAksk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS UpdateAksk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "access_key": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VIS UpdateAksk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  result
    string    处理成功时返回
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, Pattern of access_key is invalid."
}
```

## 常见错误码

该云服务暂无内置错误码数据。

# UpdateElasticCloudPhoneKeypair

更改连接弹性云手机实例的密钥对。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/elastic-cloud-phones/{{elastic_cloud_phone_id}}/update-keypair`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --elastic_cloud_phone_id
    required    string    path    弹性实例id。
  --keypair_name
    required    string    body    待更改的密钥对名称
```

## 请求示例

```bash
hcloud CPH UpdateElasticCloudPhoneKeypair --cli-profile=profileName --project_id=value --elastic_cloud_phone_id=value --keypair_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

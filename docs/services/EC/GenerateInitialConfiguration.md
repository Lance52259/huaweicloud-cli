# GenerateInitialConfiguration

生成智能企业网关设备初始配置

- 云服务：EC（EC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/enterprise-connect/intelligent-enterprise-gateway/{{ieg_id}}/equipment/{{equipment_id}}/initial-configuration`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户账号ID
  --equipment_id
    required    string    path    智能企业网关设备ID
  --ieg_id
    required    string    path    智能企业网关ID
  --password
    optional    string    body    加密URL的密码。由8-12位字符，包含数字、大写字母、小写字母，每种字符至少出现一次
```

## 请求示例

1. 执行 `hcloud EC GenerateInitialConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EC GenerateInitialConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "password": "value"
  },
  "path": {
    "domain_id": "value",
    "equipment_id": "value",
    "ieg_id": "value"
  }
}
```

```bash
hcloud EC GenerateInitialConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "equipment_id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "expire_at": "2023-01-12T17:19:13Z",
  "script_config_content": "********",
  "url_config_content": "********"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

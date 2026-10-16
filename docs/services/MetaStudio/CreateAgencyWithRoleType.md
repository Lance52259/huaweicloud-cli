# CreateAgencyWithRoleType

该接口用于创建委托。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/digital-human-chat/agency/{{role_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --role_type
    required    string    path    委托授权类型
    * CBS:对话机器人服务(CBS)访客
    * SIS:语音交互服务(SIS)调用
```

## 请求示例

```bash
hcloud MetaStudio CreateAgencyWithRoleType --cli-profile=profileName --project_id=value --role_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_id
    string    委托ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_id": "39b9cedccec1f19b33d8f7ce1a6d35b9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

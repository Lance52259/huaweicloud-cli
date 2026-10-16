# DeleteKey

- 功能介绍：计划多少天后删除密钥，可设置7天～1096天内删除密钥。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/schedule-key-deletion`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key_id
    required    string    body    密钥ID，36字节，满足正则匹配“^[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$”。
    例如：0d0466b0-e727-4d9c-b35d-f84bb474a37f。
  --pending_days
    required    string    body    计划多少天后删除密钥，取值为7到1096。
  --sequence
    optional    string    body    请求消息序列号，36字节序列号。
    例如：919c82d4-8046-4722-9094-35c3c6524cff
```

## 请求示例

```bash
hcloud KMS DeleteKey --cli-profile=profileName --project_id=value --key_id=value --pending_days=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key_id
    string    密钥ID
  key_state
    string    密钥状态：
    - 2为启用状态
    - 3为禁用状态
    - 4为计划删除状态
    - 5为等待导入状态
    - 7为冻结状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "key_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
  "key_state": "4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

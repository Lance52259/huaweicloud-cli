# UpdateSecretStage

更新凭据的版本状态。

- 云服务：CSMS（CSMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/secrets/{{secret_name}}/stages/{{stage_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --secret_name
    required    string    path    凭据名称。
  --stage_name
    required    string    path    凭据版本状态的名称。满足 '^[a-zA-Z0-9_-]{1,64}$'
  --version_id
    required    string    body    凭据的版本号标识符。
```

## 请求示例

```bash
hcloud CSMS UpdateSecretStage --cli-profile=profileName --project_id=value --secret_name=value --stage_name=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  stage.name
    string    凭据的版本状态名称。
    
    约束：最小长度1，最大长度64。
  stage.update_time
    integer    凭据的版本状态更新的时间戳，时间戳，即从1970年1月1日至该时间的总秒数。
  stage.secret_name
    string    凭据名称。
  stage.version_id
    string    凭据的版本号标识符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "stage": {
    "name": "name",
    "secret_name": "secret-name-demo",
    "update_time": 1581507580000,
    "version_id": "v1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

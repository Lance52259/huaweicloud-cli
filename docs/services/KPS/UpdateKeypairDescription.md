# UpdateKeypairDescription

更新SSH密钥对描述。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/keypairs/{{keypair_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keypair_name
    required    string    path    密钥对名称
  --keypair.description
    required    string    body    描述信息
```

## 请求示例

```bash
hcloud KPS UpdateKeypairDescription --cli-profile=profileName --project_id=value --keypair_name=value --keypair.description=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

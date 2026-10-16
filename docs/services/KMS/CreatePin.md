# CreatePin

- 功能介绍：创建pin码。

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/create-pin`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keystore_id
    optional    string    body    密钥库ID，指定密文pin时必选：
    1：管理面manage_az集群（共享卡集群）
    2：数据面共享集群(pod区)
    其它：租户专属
  --pin_type
    optional    string    body    pin码的类型，默认为“CipherText”：
    - PlainText
    - CipherText
```

## 请求示例

```bash
hcloud KMS CreatePin --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pin
    string    创建的pin码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pin": "8151014275E426C72EE7D44267XXXXX..."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

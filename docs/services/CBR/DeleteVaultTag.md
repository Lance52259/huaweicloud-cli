# DeleteVaultTag

删除存储库资源标签。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`DELETE /v3/{{project_id}}/vault/{{vault_id}}/tags/{{key}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    不能为空或空字符串，不检查长度和字符集，去掉key前后的空格后检查，去掉key前后的空格后使用。
    即使底层存在非法的tag也要能删。
  --vault_id
    required    string    path    资源id
```

## 请求示例

```bash
hcloud CBR DeleteVaultTag --cli-profile=profileName --project_id=value --key=value --vault_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

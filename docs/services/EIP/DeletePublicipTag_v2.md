# DeletePublicipTag

删除指定弹性公网IP的标签信息。其中project_id是项目ID，publicip_id 是要操作的弹性公网IP的id。key是要删除标签的键。

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`DELETE /v2.0/{{project_id}}/publicips/{{publicip_id}}/tags/{{key}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    标签的键
  --publicip_id
    required    string    path    弹性公网IP的id
```

## 请求示例

```bash
hcloud EIP DeletePublicipTag/v2 --cli-profile=profileName --project_id=value --key=value --publicip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

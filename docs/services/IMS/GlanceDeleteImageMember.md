# GlanceDeleteImageMember

该接口用于取消对某个用户的镜像共享。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`DELETE /v2/images/{{image_id}}/members/{{member_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    镜像id
  --member_id
    required    string    path    成员id
```

## 请求示例

```bash
hcloud IMS GlanceDeleteImageMember --cli-profile=profileName --image_id=value --member_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

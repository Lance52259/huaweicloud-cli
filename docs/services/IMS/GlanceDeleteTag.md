# GlanceDeleteTag

该接口主要用于删除某个镜像的自定义标签，通过该接口，用户可以将私有镜像中一些不用的标签删除。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`DELETE /v2/images/{{image_id}}/tags/{{tag}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    镜像id
  --tag
    required    string    path    新增的tag。字符串中不能包含“=”和“.”。
```

## 请求示例

```bash
hcloud IMS GlanceDeleteTag --cli-profile=profileName --image_id=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

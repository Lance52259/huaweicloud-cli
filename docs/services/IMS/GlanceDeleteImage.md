# GlanceDeleteImage

该接口主要用于删除镜像，用户可以通过该接口将自己的私有镜像删除。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`DELETE /v2/images/{{image_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像ID
  --delete_backup
    optional    boolean    body    取值为：true和false
    true：表示删除整机镜像时，同时删除其关联的云服务器备份。
    false：表示只删除整机镜像，不删除其关联的云服务器备份。
```

## 请求示例

```bash
hcloud IMS GlanceDeleteImage --cli-profile=profileName --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

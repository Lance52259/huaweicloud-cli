# BatchDeleteTags

该接口用于为指定镜像批量删除标签。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/cloudimages/{{image_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像ID。
  --tags.[N].key
    required    string    body    标签的键
  --tags.[N].value
    required    string    body    标签的值
```

## 请求示例

```bash
hcloud IMS BatchDeleteTags --cli-profile=profileName --project_id=value --image_id=value --tags.[N].key=value --tags.[N].value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

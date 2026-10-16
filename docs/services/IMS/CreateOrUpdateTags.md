# CreateOrUpdateTags

该接口主要用于为某个镜像增加或修改一个自定义标签。通过自定义标签，用户可以将镜像进行分类。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`PUT /v1/cloudimages/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    body    镜像ID。
  --image_tag.key
    optional    string    body    标签的键
  --image_tag.value
    optional    string    body    标签的值
  --tag
    optional    string    body    标签数据。
    tag和image_tag只能使用一个。
```

## 请求示例

1. 执行 `hcloud IMS CreateOrUpdateTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CreateOrUpdateTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "image_id": "value",
    "image_tag": {
      "key": "value",
      "value": "value"
    },
    "tag": "value"
  }
}
```

```bash
hcloud IMS CreateOrUpdateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

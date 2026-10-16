# ListModelVersions

查询模型的版本列表

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/models/{{model_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --model_id
    required    string    path    Service ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    模型版本名称，支持模糊查询
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --version_id
    optional    string    query    模型版本ID
```

## 请求示例

1. 执行 `hcloud DataArtsFabric ListModelVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListModelVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "model_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "version_id": "value"
  }
}
```

```bash
hcloud DataArtsFabric ListModelVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。

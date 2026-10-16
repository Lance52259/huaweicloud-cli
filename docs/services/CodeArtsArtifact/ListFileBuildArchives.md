# ListFileBuildArchives

当归档包数量庞大时，分页查询构建归档包列表，包含文件名、文件大小、下载地址、MD5校验和、构建地址、构建代码分支等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/files/archives`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --build_id
    optional    string    query    构建id
  --build_no
    optional    string    query    构建序号
  --page_no
    optional    integer    query    页数
  --page_size
    optional    integer    query    每页数据量
  --parent_id
    optional    string    query    父节点id
  --repo_branch
    optional    string    query    codehub仓库分支
```

## 请求示例

1. 执行 `hcloud CodeArtsArtifact ListFileBuildArchives --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "build_id": "value",
    "build_no": "value",
    "page_no": 1,
    "page_size": 1,
    "parent_id": "value",
    "repo_branch": "value"
  }
}
```

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    结果状态
  trace_id
    string    请求id
  result
    object    请求返回结果，接口不同，返回不同
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "delete file success!",
  "status": "success",
  "trace_id": "143006-1700618253925-55"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

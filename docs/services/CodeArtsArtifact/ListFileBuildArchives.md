# ListFileBuildArchives

当归档包数量庞大时，分页查询构建归档包列表，包含文件名、文件大小、下载地址、MD5校验和、构建地址、构建代码分支等信息。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /devreposerver/v5/files/archives`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsArtifact ListFileBuildArchives --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsArtifact ListFileBuildArchives --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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

# ModifyFCSnapshot

修改弹性云服务器快照名称和描述。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots/{{snapshot_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --server_id
    required    string    path    弹性云服务器ID。
  --snapshot_id
    required    string    path    弹性云服务器快照ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
  --description
    optional    string    body    快照描述。长度范围是0~1024的任意的字符串。
  --name
    optional    string    body    快照名称。长度范围是0~256的任意的字符串。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ModifyFCSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyFCSnapshot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value"
  },
  "path": {
    "server_id": "value",
    "snapshot_id": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ModifyFCSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。

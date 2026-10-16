# QueryFCSnapshotList

查询弹性云服务器快照列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --server_id
    required    string    path    弹性云服务器ID
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS QueryFCSnapshotList --cli-profile=profileName --server_id=value --cloud_infra_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": {
    "childSnapshots": null,
    "coreNum": 0,
    "createTime": null,
    "description": null,
    "id": "urnc",
    "includingMemorySnapshot": false,
    "memorySize": 0,
    "name": "snapshot",
    "needMemoryShot": false,
    "snapProvisionSize": -1,
    "status": null,
    "type": null,
    "volSnapshots": null,
    "volumeSizeSum": 0
  },
  "snapshots": [
    {
      "childSnapshots": null,
      "coreNum": 0,
      "createTime": "2019-03-27 08:54:19",
      "description": null,
      "id": "urn:sites:35F40774:vms:i-0000025B:snapshots:8365641",
      "includingMemorySnapshot": false,
      "memorySize": 0,
      "name": "snapshot",
      "needMemoryShot": false,
      "snapProvisionSize": -1,
      "status": "ready",
      "type": "normal",
      "volSnapshots": null,
      "volumeSizeSum": 0
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。

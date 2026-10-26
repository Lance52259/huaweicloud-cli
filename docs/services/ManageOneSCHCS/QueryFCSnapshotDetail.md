# QueryFCSnapshotDetail

查询单个弹性云服务器快照详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/snapshots/{{snapshot_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --server_id
    required    string    path    弹性云服务器ID。
  --snapshot_id
    required    string    path    弹性云服务器快照ID。
  --cloud_infra_id
    required    string    query    云资源池ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS QueryFCSnapshotDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryFCSnapshotDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "server_id": "value",
    "snapshot_id": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS QueryFCSnapshotDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "childSnapshots": [],
  "coreNum": 1,
  "createTime": "2019-03-27 08:54:19",
  "description": null,
  "id": "urn:sites:35F40774:vms:i-0000025B:snapshots:8365641",
  "includingMemorySnapshot": false,
  "memorySize": 512,
  "name": "snapshot",
  "needMemoryShot": false,
  "snapProvisionSize": -1,
  "status": "ready",
  "type": "normal",
  "volSnapshots": [],
  "volumeSizeSum": 0
}
```

## 常见错误码

该云服务暂无内置错误码数据。

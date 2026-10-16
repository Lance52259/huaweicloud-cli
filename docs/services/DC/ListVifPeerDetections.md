# ListVifPeerDetections

当您的对虚拟接口对等体发起连通性探测后，您可以通过此接口查询多次探测的信息，包括ID、探测开始时间、探测结束时间、探测状态、丢包率等。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/vif-peer-detections`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --offset
    optional    integer    query    分页偏移量
  --page_reverse
    optional    boolean    query    分页参数
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. 执行 `hcloud DC ListVifPeerDetections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListVifPeerDetections --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "page_reverse": true,
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value"
  }
}
```

```bash
hcloud DC ListVifPeerDetections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
  vif_peer_detections
    array    -
  vif_peer_detections.domain_id
    string    账号id
  vif_peer_detections.end_time
    string    探测结束时间
  vif_peer_detections.id
    string    虚拟接口对等体连通性探测实例uuid
  vif_peer_detections.loss_ratio
    integer    丢包率
  vif_peer_detections.project_id
    string    租户id
  vif_peer_detections.start_time
    string    探测开始时间
  vif_peer_detections.status
    string    探测状态，取值范围：
    - processing: 探测处理中
    - complete: 探测完成
    - error: 探测异常退出
  vif_peer_detections.vif_peer_id
    string    虚拟接口对等体实例uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "vif_peer_detections": [
    {
      "domain_id": "221d3417d0a74b2dbac5611818e23456",
      "end_time": "2025-07-05 15:15:14",
      "id": "dc3ddc64-3305-4334-b0dc-7943d0789660",
      "loss_ratio": 0,
      "project_id": "221d3417d0a74b2dbac5611818e23456",
      "start_time": "2025-07-05 15:11:14",
      "status": "processing",
      "vif_peer_id": "5a7abd33-7b9e-4c70-b721-ceb05ded5465"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

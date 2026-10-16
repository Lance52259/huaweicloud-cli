# ShowVifPeerDetection

当您的对虚拟接口对等体发起连通性探测后，您可以通过此接口查询单次探测的信息，包括ID、探测开始时间、探测结束时间、探测状态、丢包率等。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/vif-peer-detections/{{vif_peer_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vif_peer_id
    required    string    path    虚拟接口对等体ID
```

## 请求示例

```bash
hcloud DC ShowVifPeerDetection --cli-profile=profileName --project_id=value --vif_peer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
  vif_peer_detection
    string    -
  vif_peer_detection.domain_id
    string    账号id
  vif_peer_detection.end_time
    string    探测结束时间
  vif_peer_detection.id
    string    虚拟接口对等体连通性探测实例uuid
  vif_peer_detection.loss_ratio
    integer    丢包率
  vif_peer_detection.project_id
    string    租户id
  vif_peer_detection.start_time
    string    探测开始时间
  vif_peer_detection.status
    string    探测状态，取值范围：
    - processing: 探测处理中
    - complete: 探测完成
    - error: 探测异常退出
  vif_peer_detection.vif_peer_id
    string    虚拟接口对等体实例uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "string",
  "vif_peer_detection": {
    "domain_id": "221d3417d0a74b2dbac5611818e23456",
    "end_time": "2025-07-05 15:15:14",
    "id": "dc3ddc64-3305-4334-b0dc-7943d0789660",
    "loss_ratio": 0,
    "project_id": "221d3417d0a74b2dbac5611818e23456",
    "start_time": "2025-07-05 15:11:14",
    "status": "processing",
    "vif_peer_id": "5a7abd33-7b9e-4c70-b721-ceb05ded5465"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。

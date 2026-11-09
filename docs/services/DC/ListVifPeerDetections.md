# ListVifPeerDetections

当您的对虚拟接口对等体发起连通性探测后，您可以通过此接口查询多次探测的信息，包括ID、探测开始时间、探测结束时间、探测状态、丢包率等。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/vif-peer-detections`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --sort_dir
    optional    array    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListVifPeerDetections --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListVifPeerDetections --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "offset": 1,
    "page_reverse": true,
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ListVifPeerDetections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
  vif_peer_detections.[N].id
    string    虚拟接口对等体连通性探测实例uuid
  vif_peer_detections.[N].vif_peer_id
    string    虚拟接口对等体实例uuid
  vif_peer_detections.[N].project_id
    string    租户id
  vif_peer_detections.[N].domain_id
    string    账号id
  vif_peer_detections.[N].start_time
    string    探测开始时间
  vif_peer_detections.[N].end_time
    string    探测结束时间
  vif_peer_detections.[N].status
    string    探测状态，取值范围：
    - processing: 探测处理中
    - complete: 探测完成
    - error: 探测异常退出
  vif_peer_detections.[N].loss_ratio
    integer    丢包率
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

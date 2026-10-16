# BatchAttachGeipSegmentInternetBandwidth

全域弹性公网IP段批量绑定全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eip-segments/batch-attach-internet-bandwidths`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eip_segments.[N].global_eip_segment_id
    required    string    body    全域弹性公网IP段的ID
  --global_eip_segments.[N].internet_bandwidth_id
    required    string    body    全域公网带宽的ID
```

## 请求示例

1. 执行 `hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "global_eip_segments": [
      {
        "global_eip_segment_id": "value",
        "internet_bandwidth_id": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud GEIP BatchAttachGeipSegmentInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e74448c3-0594-4619-a95d-337d945b4a5f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
